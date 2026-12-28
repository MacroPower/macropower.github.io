import { DurableObject } from "cloudflare:workers";
import { relay, SOCKET_OPTIONS } from "./socket";

const PORT = 2222;
const STATE_PORT = 8080;
const SIGTERM = 15;

/** How long the container runs after the last connection closes. */
const IDLE_MS = 30_000;

/** How long a visitor waits for the container to start. */
const START_MS = 60_000;
const RETRY_MS = 250;
const GREETING_MS = 5_000;

/** How long to wait for the app to stop, which takes it up to 6 seconds. */
const STOP_MS = 10_000;

/** How long to wait for the state of the app before a stop. */
const STATE_MS = 2_000;

/** How often to wake the Durable Object while connections are open. */
const KEEP_ALIVE_MS = 60_000;

/**
 * How long the runtime keeps the container of an inactive object. The alarm
 * stops an idle container, so this applies only when the alarm fails. It is
 * longer than the time between two alarms, because the runtime must not stop a
 * container with open connections.
 */
const INACTIVE_MS = 2 * KEEP_ALIVE_MS;

// The app allows 20 sessions and tells the next visitors that it is full. These
// limits leave room for that message.
const MAX_CONNECTIONS = 40;
const MAX_CONNECTIONS_PER_CLIENT = 5;

/** Runs the SSH app in a container and connects visitors to it. */
export class TuiContainer extends DurableObject<Env> {
  readonly #container: Container;
  readonly #clients = new Map<string, number>();
  #connections = 0;
  /** Connections that use the running container. */
  #users = 0;
  #changing: Promise<void> | undefined;

  constructor(ctx: DurableObjectState, env: Env) {
    super(ctx, env);
    if (!ctx.container) throw new Error("the Durable Object has no container");
    this.#container = ctx.container;
    // The runtime stops the container of an inactive object early without this
    // timeout, which does not survive a restart of the object.
    if (this.#container.running) {
      void ctx.blockConcurrencyWhile(() => this.#container.setInactivityTimeout(INACTIVE_MS));
    }
  }

  override async connect(socket: Socket): Promise<void> {
    // The Worker passes the client as the hostname.
    const client = (await socket.opened).localAddress?.replace(/:\d+$/, "") ?? "unknown";
    const open = this.#clients.get(client) ?? 0;
    if (
      this.#connections >= MAX_CONNECTIONS ||
      (client !== "unknown" && open >= MAX_CONNECTIONS_PER_CLIENT)
    ) {
      console.log({ event: "connection refused", reason: "too many connections", client });
      return;
    }
    this.#clients.set(client, open + 1);
    this.#connections++;
    try {
      await this.ctx.storage.setAlarm(Date.now() + KEEP_ALIVE_MS);
      await this.#serve(socket);
    } catch (error) {
      console.error({ event: "connection failed", error: String(error) });
    } finally {
      this.#connections--;
      const left = (this.#clients.get(client) ?? 1) - 1;
      if (left > 0) this.#clients.set(client, left);
      else this.#clients.delete(client);
      if (this.#connections === 0) await this.ctx.storage.setAlarm(Date.now() + IDLE_MS);
    }
  }

  /**
   * Keeps the object in memory while connections are open, because a socket
   * alone does so for only 15 minutes. Without connections, the alarm marks the
   * end of the idle time.
   */
  override async alarm(): Promise<void> {
    if (this.#connections > 0) {
      await this.ctx.storage.setAlarm(Date.now() + KEEP_ALIVE_MS);
    } else if (this.#container.running) {
      console.log({ event: "container stopped", reason: "idle" });
      await this.#exclusive(() => this.#stop());
    }
  }

  async #serve(socket: Socket): Promise<void> {
    await this.#exclusive(() => this.#ensureRunning());
    this.#users++;
    try {
      const { app, greeting } = await this.#dial();
      try {
        const writer = socket.writable.getWriter();
        await writer.write(greeting);
        writer.releaseLock();
        await relay(socket, app);
      } finally {
        await app.close().catch(() => {});
      }
    } finally {
      this.#users--;
    }
  }

  /**
   * Starts or stops the container. While one change runs, every other caller
   * waits for that change instead of its own.
   */
  #exclusive(change: () => Promise<void>): Promise<void> {
    this.#changing ??= change().finally(() => {
      this.#changing = undefined;
    });
    return this.#changing;
  }

  /**
   * Starts the container when it does not run. When it runs an image from
   * before the last deploy, this replaces it, but only while nobody uses it.
   */
  async #ensureRunning(): Promise<void> {
    const container = this.#container;
    const image = container.images["app"];
    if (!image) throw new Error("the Worker has no image named app");
    if (!this.env.SSH_HOST_KEY) throw new Error("the secret SSH_HOST_KEY is not set");

    if (container.running && this.#users === 0) {
      const info = await container.inspect();
      // The image is empty while the container starts.
      if (info?.image && info.image !== image) {
        console.log({ event: "container replaced", from: info.image, to: image });
        await this.#stop();
      }
    }
    if (container.running) return;
    container.start({
      image,
      // Redraws are bursts of CPU work, and "lite" has only 1/16 of a vCPU.
      instance: { vcpu: 1, memoryMib: 256, diskMb: 2000 },
      enableInternet: false,
      env: {
        SSH_HOST_KEY: this.env.SSH_HOST_KEY,
        SSH_STATE: this.ctx.storage.kv.get<string>("state") ?? "",
        GOMEMLIMIT: "180MiB", // the instance has 256 MiB
      },
    });
    console.log({ event: "container started", image });
    await container.setInactivityTimeout(INACTIVE_MS);
  }

  async #stop(): Promise<void> {
    await this.#saveState();
    // The container can end while the object reads the state, and signal() then
    // throws.
    if (!this.#container.running) return;
    this.#container.signal(SIGTERM);
    await Promise.race([this.#container.monitor().catch(() => {}), scheduler.wait(STOP_MS)]);
    if (this.#container.running) await this.#container.destroy();
  }

  /**
   * Stores the state of the app for the next container, because some limits of
   * the app must survive a restart.
   */
  async #saveState(): Promise<void> {
    try {
      const response = await this.#container
        .getTcpPort(STATE_PORT)
        .fetch("http://container/", { signal: AbortSignal.timeout(STATE_MS) });
      if (!response.ok) throw new Error(`status ${response.status}`);
      this.ctx.storage.kv.put("state", await response.text());
    } catch (error) {
      console.error({ event: "state not saved", error: String(error) });
    }
  }

  /**
   * Connects to the app, and retries while the container starts. A connection
   * opens before the app listens, so only the greeting of the SSH server shows
   * that the app is ready.
   */
  async #dial(): Promise<{ app: Socket; greeting: Uint8Array }> {
    const deadline = Date.now() + START_MS;
    let last: unknown = "no greeting";
    let restarted = false;
    while (Date.now() < deadline) {
      if (!this.#container.running) {
        if (restarted) {
          await this.#container.monitor(); // rejects with the reason
          throw new Error("the container stopped");
        }
        // An idle container can stop as a visitor arrives.
        restarted = true;
        await this.#exclusive(() => this.#ensureRunning());
      }
      const app = this.#container.getTcpPort(PORT).connect(`10.0.0.1:${PORT}`, SOCKET_OPTIONS);
      try {
        const reader = app.readable.getReader();
        const read = await Promise.race([reader.read(), scheduler.wait(GREETING_MS)]);
        reader.releaseLock();
        if (read?.value) return { app, greeting: read.value };
      } catch (error) {
        last = error;
      }
      await Promise.allSettled([app.close()]);
      await scheduler.wait(RETRY_MS);
    }
    throw new Error(`the app did not start in ${START_MS / 1000} seconds: ${last}`);
  }
}
