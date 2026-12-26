# CLAUDE.md

Terminal version of the site, built with Bubble Tea and Wish. `README.md` covers the flags and the limits, and `worker/README.md` covers the Cloudflare deploy.

- `content/` loads the Hugo files, `markdown/` renders posts, `clip/` plays short videos, `ui/` is the app, and `server/` runs one app per SSH session. `visitor/` holds the facts about a visitor that `server/` gives to `ui/`. Never write them to the logs.
- `task test-ssh` runs golangci-lint and the tests. `task lint-ssh -- --fix` applies the automatic fixes. `task ssh` serves the app on 127.0.0.1:2222.
- `ui/print.go` answers commands such as `ssh <host> get posts`, and `server/command.go` limits them. Commands must not read files, open connections, or start processes. They look up content that the server loaded at its start.

## Hidden clip

`:rr` plays `ui/encore.bin` one time. Neither the list of aliases nor the completion shows the command, so do not add it to `commands`. `clip/` holds the format of the file and its player, and the binary embeds the file. To replace the file, give a video to `scripts/clip`, which needs ffmpeg:

```sh
go run ./scripts/clip -start 43.64s -length 17s video.mp4 > /tmp/encore.bin && mv /tmp/encore.bin ui/encore.bin
```

One play sends several megabytes, and Cloudflare Spectrum bills for traffic, so all visitors together share the limit in `newEncores`.

## Refused changes

`ui/access.go` answers `ctrl-k`, `:delete`, `:edit`, and `:scale` for the content of the site. These jokes must never change the `content.Site`, because all sessions share it. The second replica that `:scale` adds to the CV exists only in the `model` of one session.

## Simulated cluster

`ui/cluster.go` holds the pods of `:pods`, `ui/pods.go` shows them, `ui/podtext.go` holds their jokes and logs, and `ui/helm.go` answers `:helm`. `ui/secrets.go` holds the Secrets of `:secrets`.

- `coffee-operator` crashes until the visitor runs `:helm upgrade coffee-operator --set beans=1`. Then `jacob-1` gets its coffee and starts. The event names the release, the logs name the value, the Secret of the release holds `beans: 0`, and a wrong `:helm` command shows the syntax. The shell of etcd holds the same Secret as a file, and its history shows how to decode it. When you change one of these texts, check that a visitor can still solve the puzzle.
- The cluster holds one pod per app and at most one useful timer per pod, so deletions do not use more memory. Do not keep the deleted pods.
- `ui/shell.go` is the shell of etcd, `ui/shellcommands.go` holds its commands, and `ui/shellfiles.go` holds its files. A command must never use the file system, the environment, or the network of the server. `TestAppImports` enforces this for all of `ui/`.
- Visitors choose the input of the shell, so limit what each new command returns. The limits are at the top of `ui/shell.go`.
- The Secret `bootstrap-token-nggyup` leads to the hidden clip. Keep its description and the docs for visitors as plain as those of a real bootstrap token.
- Never give a Secret a value that looks like a real credential, because the repository is public and secret scanners report such values.
- The app handles `podDue` before it checks for a clip. A timer that ends during the clip would otherwise leave its pod in that status until the visitor deletes it.

## Terminal progress

`ui/progress.go` sets the progress bar of the terminal from the position in a post or the CV. The escape code is OSC 9;4, and some terminals show a desktop notification for every OSC 9. So the app sends it only to the terminals and versions in `progressTerminals`. SSH clients do not send `TERM_PROGRAM`, so the app finds the name and the version with an XTVERSION query at its start. Before you add a terminal, check that it answers that query. Bubble Tea ends the code with BEL, so check also that the terminal accepts an OSC 9;4 with that end.

Some terminals hide the progress when no update arrives for some time, which is 15 seconds in Ghostty and iTerm2. Bubble Tea sends the value only when it changes, so the progress disappears when the visitor does not scroll. The app does not send the value again, because that needs a tick in every open session.

## Version string

`ssh -v` prints the version string of the server, which holds a hidden hint about a command of the app. `version` in `server/server.go` sets it. When you rename the command that the string names, change the string too.

## Performance

All visitors share one container with 1 vCPU and 256 MiB of memory, which `worker/src/container.ts` sets. CPU time is the scarce resource, and drawing uses most of it.

- Bubble Tea calls `View` after every event, and `View` draws the whole screen. One key costs about 1 ms of CPU time on a fast machine, mostly in the renderer of Bubble Tea.
- Draw with the `style` type of `ui/theme.go`, not with `lipgloss.Style`, because Lipgloss computes its escape codes again for every text. Measure text with `width` in `ui/format.go`, not with `ansi.StringWidth`, which is much slower for ASCII.
- The first render of a long post costs 10 to 20 ms. Sessions share the rendered articles through `library` in `ui/library.go`, so never change a `page`.
- `server/pace.go` limits each session to 30 draws a second. Without it, a held key or a trackpad queues draws, and the screen keeps scrolling for seconds after the release. The app still gets every event.
- `Update` runs for every event without a limit, so keep it cheap. Render posts and other long text only when the width changes, as `reader.resize` does.
- `View` can run up to 33 ms after `Update`, and not once per event. Do not count on a draw between two events.
- Do not add animations or fast ticks, because each tick costs a draw in every open session. The clip in `ui/encore.go` ticks only in the session that plays it, and it sends its frames with `tea.Raw`, which skips the renderer.

Measure a change to the drawing code before and after:

```sh
go test ./ui -run '^$' -bench Key -benchmem
```

Fast computers hide lag. To feel it, build the image and run it with less CPU than production, such as `docker run --cpus 0.06 --memory 256m`. Then hold a key in a long post in a large window. The screen must stop when you release the key.
