# jacobcolvin.com over SSH

This Go program serves the posts, projects, sponsors, and CV of jacobcolvin.com as a terminal app over SSH. It also prints them for commands such as `ssh -p 2222 127.0.0.1 cv`. It is built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Wish](https://github.com/charmbracelet/wish).

## Usage

Start the server in this directory. `devbox shell` puts Go on PATH.

```sh
go run .
```

Then connect from another terminal. Any user name works, and the server asks for no key or password.

```sh
ssh -p 2222 127.0.0.1
```

Press `?` in the app for its keys, and `q` to quit. After you quit, a line in your terminal shows the length of your visit, the number of posts that you opened, and the command to come back.

The app reports how far you are in a post or the CV as terminal progress. Depending on the terminal, the progress shows in the window, the tab, or the taskbar. The app asks the terminal for its name and version, and reports progress only to the versions that [ui/progress.go](ui/progress.go) lists. Windows Terminal supports progress but does not answer the question, so it shows none. GNOME Terminal supports progress but ignores the form of the code that the app sends, so it shows none.

Some terminals, such as Ghostty and iTerm2, hide the progress after 15 seconds without a change. It returns when you scroll.

Posts show their images above the links to them, as still pictures. Kitty 0.28 and later and Ghostty show the pictures in full. Other terminals show them as colored half blocks, also when tmux or GNU screen runs inside Kitty or Ghostty. A terminal without color shows only the links. At most 6 pictures show in full at the same time in all sessions together, and further ones show as half blocks.

Visitors cannot change the site. `ctrl-k` and the commands `:delete`, `:edit`, and `:scale` answer with the error that Kubernetes gives to a user without the right to do so. The one exception is `:scale` on the CV, which adds a second replica to the CV table of that session.

`:pods` lists the pods of a simulated `kube-system` namespace, where visitors can delete the pods. Each session has its own namespace, and its changes end with the session. No real cluster is behind it, and no pod stands for a visitor. One of the pods crashes, and the app holds the clues to repair it with `:helm`.

`:secrets` lists the Secrets of the same namespace. Their values are jokes, not credentials. `y` shows a Secret as YAML with its values in base64, `c` copies that YAML, and `x` decodes the values in place. A second `x` hides them again.

`s` in the list of pods opens a simulated shell in the pod of etcd. It has commands such as `ls`, `cat`, and `neofetch`, and its files hold the posts and the values that `:secrets` lists. `*` stands for the names of files, such as in `cat posts/*`. The shell never starts a process, and its paths reach only files that the app makes up. `exit` and `ctrl-d` go back to the pods. In the shell, `ctrl-c` drops the line instead of ending the session. Other pods have no shell, so `s` shows the error of `kubectl exec` there.

`task ssh` and `task test-ssh` run the server and its checks from the root of the repository.

## Flags

| Flag               | Default             | Meaning                                                                                   |
| ------------------ | ------------------- | ----------------------------------------------------------------------------------------- |
| `-addr`            | `127.0.0.1:2222`    | Address to listen on                                                                      |
| `-site`            | `..`                | Directory that holds `hugo.toml`                                                          |
| `-key`             | `.ssh/host_ed25519` | Host key file, created when absent                                                        |
| `-key-env`         | none                | Environment variable that holds the host key, instead of `-key`                           |
| `-idle-timeout`    | `30m`               | Time without input that ends a session                                                    |
| `-session-timeout` | `4h`                | Time that ends a connection                                                               |
| `-max-sessions`    | `100`               | Limit of open sessions                                                                    |
| `-rate`            | `30`                | Limit of new sessions per minute from one address. `0` turns off every limit per address. |
| `-state-addr`      | none                | Address that serves the state for `-state-env` over HTTP                                  |
| `-state-env`       | none                | Environment variable that holds the state of the previous run                             |

The state holds the use of the shared limits on traffic, so that a restart does not reset them. To keep it, read the state from `-state-addr` before you stop the server, and put it in the variable of `-state-env` for the next start. The server ignores a state that it cannot read. Let only trusted clients reach `-state-addr`, because it answers every request.

The server also limits the open connections of one address. All IPv6 addresses with the same first 64 bits count as one address. Behind a proxy that hides the addresses of visitors, every visitor counts as one address, so set `-rate 0` there.

A session in a window of 120 by 36 takes about 2 MB of memory. The largest window that the app fills, 300 by 100, takes about 10 MB. The server tries to use less than 512 MB. To change that limit, set the environment variable `GOMEMLIMIT`, for example to `1GiB`.

Keep the host key file. Visitors get a warning from their SSH client when the key changes. With `-key-env`, the server never creates a key, and it does not start when the variable is empty.

## Access

Sessions without a command run the app. Commands print a part of the site to the standard output, so you can send it to other programs. A command that works ends with status 0. These are examples:

```sh
ssh -p 2222 127.0.0.1 cv | less
ssh -p 2222 127.0.0.1 get posts -o yaml
ssh -p 2222 127.0.0.1 cv.pdf > cv.pdf
```

| Command                                                   | Output                                                                 |
| --------------------------------------------------------- | ---------------------------------------------------------------------- |
| `posts`, `projects`, `links`, `sponsors`, `events`        | A table                                                                |
| `cv`                                                      | The text of the CV                                                     |
| `cv.pdf`                                                  | The CV as a PDF file                                                   |
| `posts NAME`                                              | The text of the post. Without a terminal, a list of its links follows. |
| `projects NAME`, `cv NAME`, `links NAME`, `sponsors NAME` | A description of the entry                                             |
| `events NAME`                                             | The same as for the post, the project, or the CV entry of the event    |
| `get` before any command except `cv.pdf` and `help`       | A table, such as the entries of the CV for `get cv`                    |
| `help`                                                    | The list of commands                                                   |

The aliases that the command bar has for these commands, such as `blog` for `posts`, also work. Add `-o yaml` to any command except `cv.pdf` and `help` to print YAML instead of a table or a text. `events -o yaml` prints each post, project, and CV entry one time, also when it has more than one event. For a command that the server does not know, it prints the list of commands to the standard error and ends the session with status 1.

The output has color only in a terminal, such as with `ssh -t`. The server never starts a process for a command. The commands print content that the server loaded at its start.

Each command takes one of the `-max-sessions` slots while it runs, and counts as a session for `-rate`. All visitors together can run 60 commands at once and then one per second. That limit also applies with `-rate 0`. The server closes the connection of a client that does not receive the output within one minute. After the server has sent all of the output, the connection remains open for another minute, so that a slow program can read the rest.

The server refuses SFTP, and the forwarding of ports, agents, and X11. It closes a connection that has no session for 30 seconds, or for one minute after a command. Its logs hold neither the addresses nor the user names of visitors, nor their commands, nor what they read.

In a window of at least 76 by 28, the header shows each visitor the facts of their own connection. These are the user name, the SSH client, the terminal, the key exchange, and the round-trip time. The server measures that time once per connection, when the app starts for the first time. The header leaves out a fact that the client does not supply.

## Idle sessions

A key, a mouse event, a paste, or a return to the window of the session starts the idle time again. One minute before `-idle-timeout` ends the session, the server sends a desktop notification to a visitor who looks at another window. When `-idle-timeout` is shorter than two minutes, the notification comes at half of it. The notification shows only in a terminal that supports notifications, and not when the SSH client runs in `tmux`.

## Deployment

[worker/README.md](worker/README.md) covers the Cloudflare Worker that runs the server in a container. [Dockerfile](Dockerfile) builds the image, which holds only the server and the files that it reads. Build it from the root of the repository:

```sh
docker build -f ssh/Dockerfile .
```

## Content

The server reads the files of the Hugo site once, when it starts. Restart it to show new content.

| Content                | Source                                              |
| ---------------------- | --------------------------------------------------- |
| Name, email, and links | `hugo.toml`                                         |
| Posts                  | `content/posts/`                                    |
| Images of posts        | `ui/pictures/`, which the binary holds              |
| Projects               | `data/projects.yaml`, from `task populate-projects` |
| Sponsors               | `data/sponsors.yaml`, from `task populate-sponsors` |
| CV                     | `data/cv.yaml`, from `task populate-cv`             |
| Events                 | The dates of the posts, the projects, and the CV    |
| `cv.pdf`               | `static/files/ColvinJacobCV.pdf`                    |

The app shows the posts that a production Hugo build publishes, so it leaves out drafts and posts whose date has not come. After that date, the website needs a build and this server needs a restart to show the post.

Hugo shortcodes in a post need a conversion in [content/clean.go](content/clean.go). The server does not start, and its tests fail, when a published post uses one without a conversion.

Each image of a post needs a picture in [ui/pictures](ui/pictures), because the server does not fetch images. [CLAUDE.md](CLAUDE.md) covers how to make one. The tests fail when a published post has an image without a picture.

The website shows the CV as a PDF. `task populate-cv` reads the text of that PDF with `pdftotext` and writes `data/cv.yaml`. It stops with an error, and does not change the file, when it finds a line in the PDF that it does not recognize. To support a new layout, change [scripts/cvyaml](scripts/cvyaml/main.go).
