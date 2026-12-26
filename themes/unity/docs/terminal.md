# Home terminal

These rules cover the shell under `assets/unity/js/shell/` and the window that holds it. [scripts.md](scripts.md) covers the data that the page passes to it.

- A new terminal command is a `shell/commands/*.ts` module appended to `ALL_COMMANDS` in `commands/all.ts`, which both the entrypoint and the test kit consume. Set `builtin: true` only for commands bash treats as builtins, because the flag decides whether `/usr/bin/<name>` exists.
- The shell core in `shell/` imports `terminal.ts` as a type only, so it runs headless. `shell/testkit.ts` runs the same programs through the shell and real bash and asserts they agree. Its `type()` delivers each argument as one input event, as xterm.js delivers a keypress or a paste, and `readline.test.ts` drives the line editor through it. Keep `vfs.ts` DOM-free and deterministic. Written nodes and undated posts and pages use the fixed `SESSION_MTIME`, and sizes derive from content, so golden `ls` output stays stable.
- The shell's prompt retitles the terminal's window after each change of directory, such as `user@host: ~/posts`. Like PS1 in Ubuntu's `.bashrc`, it writes an OSC title sequence, which `TerminalIO` reports through `onTitleChange`. The shell bundle sends each title as the `up:page-window-title` event, and the app bundle writes it to the titlebar and the top panel. The island's `cwdTitle` turns the sequence on only when the window shows the login's title, so a home's own title stays.
- The terminal prints English in every language, like the bash it imitates.
