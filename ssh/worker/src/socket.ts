export const SOCKET_OPTIONS: SocketOptions = { allowHalfOpen: true, secureTransport: "off" };

/**
 * How long a connection can last. The app ends its connections after 4 hours
 * and 30 seconds. A client that stops reading hides that end behind the output
 * that it did not read, so the relay needs a limit of its own.
 */
const MAX_CONNECTION_MS = (4 * 60 + 2) * 60_000;

/** How long to wait for the sockets to close. */
const CLOSE_MS = 1_000;

/**
 * Copies bytes in both directions until the server ends the connection, either
 * side fails, or the time limit passes. Then it closes both sockets and returns
 * why the copy ended.
 */
export async function relay(client: Socket, server: Socket): Promise<string> {
  const limit = new AbortController();
  const timer = setTimeout(() => limit.abort(new Error("time limit")), MAX_CONNECTION_MS);
  const toServer = client.readable.pipeTo(server.writable, { signal: limit.signal });
  const toClient = server.readable.pipeTo(client.writable, { signal: limit.signal });
  try {
    // A client that closes its side can still receive the rest of the output,
    // so only the end of the output ends the connection.
    await Promise.race([toClient, toServer.then(() => toClient)]);
    return "closed";
  } catch (error) {
    return String(error);
  } finally {
    // A timer that remains keeps the Durable Object in memory.
    clearTimeout(timer);
    const closed = Promise.allSettled([client.close(), server.close(), toServer, toClient]);
    await Promise.race([closed, scheduler.wait(CLOSE_MS)]);
  }
}

/**
 * Returns the part of an address, such as `203.0.113.7:12345`, that the limits
 * count as one client. One IPv6 user has all the addresses that start with the
 * same 64 bits, so for IPv6 it is those bits. The result is a valid hostname.
 */
export function clientOf(address: string | undefined): string | undefined {
  const ip = address?.match(/^\[?(.*?)\]?:\d+$/)?.[1];
  if (!ip) return undefined;
  if (!ip.includes(":")) return ip;
  const mapped = ip.match(/^::ffff:([\d.]+)$/i)?.[1];
  if (mapped) return mapped;
  const [head = "", tail] = ip.split("::");
  const groups = head ? head.split(":") : [];
  const rest = tail ? tail.split(":").length : 0;
  while (tail !== undefined && groups.length < 8 - rest) groups.push("0");
  return groups.slice(0, 4).map((group) => Number.parseInt(group, 16).toString(16)).join("-");
}
