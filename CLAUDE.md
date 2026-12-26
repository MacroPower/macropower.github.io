# CLAUDE.md

Hugo site for jacobcolvin.com, deployed to GitHub Pages from `main`. The only theme is `themes/unity/`. It lives in-tree but stands alone as a theme with its own README and CLAUDE.md. Before you change anything under it, read its CLAUDE.md, which names the file under `themes/unity/docs/` that holds the rules for each area.

## Commands

- `devbox shell` puts the pinned Hugo and Node on PATH and installs the git hooks.
- `hugo server -D` serves the site locally with drafts. `hugo --minify` is the production build CI runs.
- `task check` runs every check of the site and of `ssh/` in parallel. Run it before you finish a change. It first runs `npm ci` when a package file is newer than `node_modules/`, and it prints only the output of the checks that fail. You can run it in several worktrees at the same time. `ssh/worker/` has its own check.
- `task --list` names a task for each part of `task check`, such as `task typecheck`, `task lint`, or `task test-sites`. Run only the parts that your change can break until you finish. `package.json` holds the npm scripts that CI runs. They also cover the site's own scripts under `assets/js/`, through `vitest.config.js`, `tsconfig.site.json`, and `biome.site.json`.
- The root `package.json` is an npm workspace over `themes/unity`, and most of its scripts call the theme's. Add dev dependencies to the theme's `package.json`, then run `npm install` at the root to update the one `package-lock.json`. The root `package.json` itself holds only Three.js, which Hugo bundles from `node_modules/` into the crochet page, and its types. So `hugo` fails until `npm ci` or `task install` has run.
- `task test-sites` builds the theme's example site and a set of small sites with every Hugo warning fatal, then checks their output. CI runs it after the site build. `.github/workflows/theme-hugo-latest.yml` runs it on the newest Hugo release every week, and on each pull request or push to `main` that changes the theme.
- `task test-browser` loads every page of the theme's example site in Chromium. It fails on any uncaught exception or console error that a page raises while it loads and starts the desktop. It also fails on each inline script or style that the theme's Content Security Policy blocks. It then builds the site and runs the specs under `tests/browser/`, which drive the crochet page under the same policy. Run `npx playwright install chromium` once to download the browser. CI runs it in its own job, and the deploy waits for it.
- `task populate-projects` regenerates `data/projects.yaml` from GitHub.
- `task populate-cv` regenerates `data/cv.yaml` from `static/files/ColvinJacobCV.pdf`. Run it after each change to the PDF.
- `task ssh` serves the site as a terminal app on 127.0.0.1:2222. `task test-ssh` runs the same checks on `ssh/` as `.github/workflows/ssh.yml`.
- `npm run typecheck` in `ssh/worker/` checks the Cloudflare Worker that serves the SSH site. A push to `main` that changes `ssh/`, `content/`, `data/`, `hugo.toml`, or the PDF of the CV deploys it through `.github/workflows/ssh.yml`. `ssh/worker/README.md` covers the setup. The Worker has its own `package-lock.json` and is not part of the npm workspace.

## Rules

- Load the `prose` skill before writing any prose, including docs, comments, and commit messages.
- `ssh/` is a Go module that reads `hugo.toml`, `content/posts/`, `data/`, and `static/files/ColvinJacobCV.pdf`. Hugo reads none of `ssh/` and does not use `data/cv.yaml`. A published post with a shortcode that `ssh/content/clean.go` does not convert fails the tests of `ssh/`, so add its conversion there. A published post with an image that has no picture in `ssh/ui/pictures/` also fails them, and `ssh/CLAUDE.md` covers how to make one.
- `ssh/Dockerfile` copies only what `.dockerignore` allows, so a new file that the server reads needs an entry in both.
- `devbox.json`, `ssh/Dockerfile`, and `.github/workflows/ssh.yml` all pin the Go version. The `go` line in `ssh/go.mod` must not be newer than that version.
- `devbox.json` and `.github/workflows/ssh.yml` both pin the golangci-lint version.
- `devbox.json` and `.github/workflows/gh-pages.yml` both pin the Hugo and Node versions, so bump a version in both files together. The `worker` and `deploy` jobs in `.github/workflows/ssh.yml` pin the same Node version. The `theme-floor` job in `gh-pages.yml` pins the theme's minimum Hugo instead, so that pin moves only with the theme's floor.
- Post URLs follow `/posts/:year/:month/:title/`, so changing a post's title or date breaks its URL. The `slug` front matter names only the post's file in the home terminal, not its URL.
- PRs build but do not deploy, and the site has no preview environment. Validate changes with `hugo server`.
- The crochet page belongs to the site, not to the theme. `layouts/crochet.html` renders it, `assets/js/crochet/` holds its plain JavaScript with JSDoc types, and `assets/css/crochet.css` styles only that page. `notation.js`, `link.js`, `geometry.js`, `assembly.js`, `vector.js`, and `yarn.js` do not touch the DOM, so their tests run in Node. `viewer.js` is the only module that imports Three.js.
- `geometry.js` computes the 3D shape of a piece from its stitch counts and never uses a random number, so a pattern always gives the same model. Its limits keep the largest pattern to a fraction of a second, because the page builds the model again after each edit of the piece.
- `assembly.js` places the pieces where the seams of a pattern join them, and it bends each sewn piece into its pose. It works on the shapes that `geometry.js` returns, and it has the same limits on randomness and time.
- `YARNS` in `assets/js/crochet/yarn.js` lists the yarns of the crochet page. To add a yarn, add a row there and the label to the browser test of the menu. Never rename or remove a row, because links hold its name.
- `package.json` pins the exact version of `three` and of `@types/three`, so change both together. A browser test checks that only the crochet page loads Three.js and that the bundle keeps its licence notice.
- `assets/js/crochet/prompt.md` is the only description of the crochet notation that `assets/js/crochet/notation.js` parses, so change both together. **Copy instructions** copies it for a language model, which sees neither the page nor this repository. Write notation in code spans or in code blocks with the label `crochet`, because `prompt.test.js` parses each of them. Write the terms of other patterns in quotes.
- A share link holds the text of a pattern, so a change to the notation or to `link.js` must keep reading the links that people already shared.
- A crochet link can come from a stranger. Keep the limits on its size and on the stitches of a pattern, and never write its text to the page as HTML. Use `textContent`, `value`, `Option`, or an ARIA label.
- To customize a theme template or asset, copy it to the same path at the repo root. The theme's README lists the hooks that avoid copying, such as `assets/css/custom.css` and the `extend-head.html`, `extend-footer.html`, and `extend-post.html` partials under `layouts/_partials/`.
