import type { Command } from "../shell";
import { color, PALETTE } from "../ansi";
import { navigate } from "./nav";

export const sudo: Command = {
  name: "sudo",
  summary: "execute a command as another user",
  hidden: true,
  run(ctx) {
    ctx.writeln(`${ctx.data.handle} is not in the sudoers file. This incident will be reported.`);
    return 1;
  },
};

// The letters of the OpenSSH options that take a value, from ssh(1).
const SSH_VALUE_OPTIONS = "BbcDEeFIiJLlmOoPpQRSWw";

// The host and port that ssh's arguments name. The host is empty when the
// arguments do not name a destination.
function sshTarget(args: readonly string[]): { host: string; port: string } {
  let port = "22";
  for (let i = 0; i < args.length; i++) {
    const arg = args[i] ?? "";
    if (!arg.startsWith("-")) return { host: arg.slice(arg.lastIndexOf("@") + 1), port };
    // Flags can share one argument, and a value can follow its letter
    // directly, as in -vp2222.
    for (let j = 1; j < arg.length; j++) {
      const letter = arg[j] ?? "";
      if (!SSH_VALUE_OPTIONS.includes(letter)) continue;
      const value = arg.slice(j + 1) || (args[++i] ?? "");
      if (letter === "p") port = value;
      break;
    }
  }
  return { host: "", port };
}

// Fails the way ssh does without a route to the host. A page cannot open a
// TCP connection, so the message sends the visitor to their own terminal.
export const ssh: Command = {
  name: "ssh",
  summary: "OpenSSH remote login client",
  usage: "ssh [-p port] [user@]host",
  hidden: true,
  run(ctx) {
    const { host, port } = sshTarget(ctx.args);
    if (!host) {
      ctx.errln("usage: ssh [-p port] [user@]host");
      return 255;
    }
    ctx.errln(`ssh: connect to host ${host} port ${port}: Network is unreachable`);
    ctx.errln(color(PALETTE.green, "Hint: Try using your own terminal for this command."));
    return 255;
  },
};

// Launches the site's solitaire table when one exists (any page with
// `layout = "solitaire"`). Like every hidden command, it never gets a
// /usr/bin stub, and completion and the did-you-mean hint leave it out.
export const solitaire: Command = {
  name: "solitaire",
  summary: "deal a game of klondike",
  hidden: true,
  run(ctx) {
    const url = ctx.data.solitaire;
    if (!url) {
      ctx.errln("solitaire: no deck installed");
      return 1;
    }
    ctx.writeln("Shuffling...");
    navigate(url);
    return 0;
  },
};

export const exit: Command = {
  name: "exit",
  summary: "close the session",
  builtin: true,
  hidden: true,
  run(ctx) {
    ctx.writeln("logout");
    ctx.writeln(`Connection to ${ctx.data.host} closed.`);
    // End the read loop: in production the host disposes the terminal and
    // shows the reconnect overlay (index.ts); headless shells keep prompting.
    ctx.requestExit();
    return 0;
  },
};
