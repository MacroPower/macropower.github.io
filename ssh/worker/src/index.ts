import { TuiContainer } from "./container";
import { clientOf, relay, SOCKET_OPTIONS } from "./socket";

export { TuiContainer };

// Every connection reaches the same Durable Object, so all visitors share one
// container.
const INSTANCE = "tui";

export default {
  /** Receives a visitor's TCP connection from Spectrum. */
  async connect(socket, env) {
    const { remoteAddress } = await socket.opened;
    const client = clientOf(remoteAddress);
    // Without an address, all visitors would share one limit.
    const { success } = client ? await env.CONNECTIONS.limit({ key: client }) : { success: true };
    console.log({ event: success ? "connection opened" : "connection refused", remoteAddress });
    if (!success) return;

    // The hostname tells the Durable Object which client connects.
    const upstream = env.TUI.getByName(INSTANCE).connect(
      { hostname: client ?? "unknown", port: 22 },
      SOCKET_OPTIONS,
    );
    const start = Date.now();
    const reason = await relay(socket, upstream);
    console.log({ event: "connection closed", remoteAddress, ms: Date.now() - start, reason });
  },
} satisfies ExportedHandler<Env>;
