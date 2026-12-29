# CLAUDE.md

Terminal version of the site, built with Bubble Tea and Wish. `README.md` covers the flags and the limits, and `worker/README.md` covers the Cloudflare deploy.

- `content/` loads the Hugo files, `markdown/` renders posts, `clip/` plays short videos, `ui/` is the app, and `server/` runs one app per SSH session. `visitor/` holds the facts about a visitor that `server/` gives to `ui/`. Never write them to the logs.
- `task test-ssh` runs golangci-lint and the tests. `task lint-ssh -- --fix` applies the automatic fixes. `task ssh` serves the app on 127.0.0.1:2222.
- `task ssh-shot -- ':pods' Enter j s` builds the app, drives it in tmux at 80x24 and at 160x45, and prints the screen after each step. Use it to look at a change, instead of a tmux script of your own. `task ssh-shot -- -h` lists the flags.
- When you run `golangci-lint run --fix`, always add `--disable govet`. The fix of govet for `fieldalignment` reorders the fields of a struct and deletes their comments, and the run then reports `0 issues`. `task lint-ssh -- --fix` adds the flag, so that run does not report the findings of govet. Run `task lint-ssh` after it, and reorder the fields by hand when it reports `fieldalignment`.
- `ui/print.go` answers commands such as `ssh <host> get posts`, and `server/command.go` limits them. Commands must not read files, open connections, or start processes. They look up content that the server loaded at its start.

## Hidden clip

`:rr` plays `ui/encore.bin` one time. Neither the list of aliases nor the completion shows the command, so do not add it to `commands`. `clip/` holds the format of the file and its player, and the binary embeds the file. To replace the file, give a video to `scripts/clip`, which needs ffmpeg:

```sh
go run ./scripts/clip -start 43.64s -length 17s video.mp4 > /tmp/encore.bin && mv /tmp/encore.bin ui/encore.bin
```

The terminal bell rings on the notes of "give you up, never gonna let you down". `encoreNotes` in `ui/encore.go` holds their times, which count from the start of the clip. When you change `-start`, change the times too. Keep the bell out of `README.md` and the help.

The login name `rick` plays the same clip and then ends the session. `ui/cameo.go` handles that session, which never shows the app. When the clip cannot play, the visitor reads the reason that `:rr` gives, after the session ends. Keep the name out of `README.md` and the help, as `:rr` is.

One play sends several megabytes, and Cloudflare Spectrum bills for traffic, so all visitors together share the limit in `newEncores`. The plays of `rick` count toward it. The container restarts after each short pause without visitors, so `App.State` and `App.Restore` in `ui/state.go` carry the limit to the next process.

## Pictures

`ui/pictures/` holds a still picture for each image in the posts, and the binary embeds them. `pictureFile` in `ui/pictures.go` makes the name of the file from the URL of the image. The tests name the file that is missing, and each file that no post uses. To make a picture from a PNG or JPEG image, run ImageMagick in this directory:

```sh
magick image.png -background white -alpha remove -resize 760 -dither None -colors 64 -strip PNG8:ui/pictures/<name>
```

- A width of 760 pixels is 10 pixels for each column of the text, which is the size that Bubble Tea sends. Few colors make the traffic smaller.
- For a GIF, first save one frame with `ffmpeg -ss <seconds> -i image.gif -frames:v 1 image.png`. ImageMagick reads only the part of a frame that changed.
- For an SVG, take a screenshot in a browser. Other converters do not draw the labels of diagrams.net in full.
- When the license of an image asks for its text in each copy, add the text beside the picture as `<name>.LICENSE`.

Only the terminals in `sharpTerminals` get pictures through `View.Images`. For every other terminal, the page itself holds half blocks, for these reasons:

- The first view with an image makes Bubble Tea ask the terminal about Kitty graphics. Some terminals, such as Terminal.app and urxvt, print that question as text.
- Without the variable `TMUX`, which SSH clients do not send, Bubble Tea sends Sixel to a tmux that supports it. When the terminal around tmux does not support Sixel, tmux prints a placeholder text.
- With Sixel and the iTerm2 protocol, Bubble Tea sends the whole picture again after each scrolled line. With the Kitty protocol, it sends the picture one time.

A picture costs 30 to 142 KB of traffic and up to 1.6 MB of memory in the session that shows it. `gallery` limits both for all visitors together, and `App.State` carries its limit on the traffic to the next process. With `task load-ssh`, the peak memory was 217 to 227 MiB with 6 full pictures, 221 to 245 MiB with 12, and 212 to 216 MiB without pictures (`-terminal xterm`). Without pictures, it reached 232 MiB in a run when other programs used the CPU. So measure the peak before you raise `mostSharp`. `server/session.go` drops the reports of the size of a cell, because Bubble Tea allocates a picture for the size that the client claims.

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
- Bubble Tea draws only the rows that changed. Each other row keeps the whole text of the screen that drew it in memory, which is up to 50 KB in a large window. `trail` in `ui/trail.go` limits how many screens the rows keep. So give the text of a full screen to `trail.limit`, as `View` does.
- `View` can run up to 33 ms after `Update`, and not once per event. Do not count on a draw between two events.
- Do not add animations or fast ticks, because each tick costs a draw in every open session. The clip in `ui/encore.go` ticks only in the session that plays it, and it sends its frames with `tea.Raw`, which skips the renderer.

Measure a change to the drawing code before and after:

```sh
go test ./ui -run '^$' -bench Key -benchmem
```

Measure the peak memory before and after a change that can raise it, such as a new limit or a new buffer per session:

```sh
task load-ssh
```

It builds the image and runs it in Docker with the limits of the production container. `scripts/load` then opens 20 sessions of 300 by 100, and prints `memory.peak` and `oom_kill` after each step. The peak differs by up to 25 MiB between runs, and it can be higher when other programs use the CPU. So compare several runs on an idle computer. `task load-ssh -- -h` lists the flags.

When you add a view that needs much memory, add it to `steps` in `scripts/load/users.go`. Give its keys a text that shows only when they work, so that the load and its test fail when the keys do nothing.

Fast computers hide lag. To feel it, build the image and run it with less CPU than production, such as `docker run --cpus 0.06 --memory 256m`. Then hold a key in a long post in a large window. The screen must stop when you release the key.
