# jacobcolvin.com

My personal website, built with the in-tree [unity](themes/unity/README.md) Hugo theme.

## Development

```sh
devbox shell     # pinned Hugo and Node on PATH
npm ci           # Three.js for the crochet page, and the dev tooling
hugo server -D   # local dev server with drafts
hugo --minify    # production build into public/
```

The same posts, projects, and CV are also a terminal app over SSH. [ssh/README.md](ssh/README.md) covers it.

```sh
task ssh                     # serve the app on 127.0.0.1:2222
ssh -p 2222 127.0.0.1        # open it from another terminal
```

## Checks

```sh
task check             # every check below in parallel, prints only failures
npm test               # Vitest suites of the theme and the site
npm run typecheck      # production sources, and the site's scripts
npm run typecheck:test # test sources
npm run typecheck:node # dev scripts and Vitest config
npm run lint           # Biome over the theme and the site's scripts
npm run test:sites     # theme example and bare sites, warnings fatal
npm run test:browser   # theme example pages and the crochet page in Chromium
task test-ssh          # SSH site: golangci-lint and tests
```

`task check` also builds the site, and it installs the npm packages when they do not match the package files. Its browser tests need Chromium, so run `npx playwright install chromium` once.

The root `package.json` is an npm workspace over the theme, and the npm commands use the theme's dev dependencies. `npm test`, `npm run typecheck`, `npm run lint`, and `npm run test:browser` also check the site's own scripts under `assets/js/`.

## Crochet

[jacobcolvin.com/crochet](https://jacobcolvin.com/crochet/) checks a crochet pattern in a short notation and keeps it in the address, so a link shares it. It also draws the sewn toy and each piece in 3D from the stitch counts, in a choice of yarns. In a wide window, a visitor drags the borders between the panes to resize them. The scripts are plain JavaScript under `assets/js/crochet/`, and [Three.js](https://threejs.org/) draws the model. **Copy instructions** copies [a prompt](assets/js/crochet/prompt.md) that teaches the notation to an AI chat, which can then convert a written pattern for the page.
