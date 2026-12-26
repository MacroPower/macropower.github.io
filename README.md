# jacobcolvin.com

My personal website, built with the in-tree [unity](themes/unity/README.md) Hugo theme.

## Development

```sh
devbox shell     # pinned Hugo and Node on PATH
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
npm test               # Vitest suites
npm run typecheck      # production sources
npm run typecheck:test # test sources
npm run typecheck:node # dev scripts and Vitest config
npm run test:sites     # theme example and bare sites, warnings fatal
npm run test:browser   # theme example pages in Chromium
task test-ssh          # SSH site: golangci-lint and tests
```

The root `package.json` is an npm workspace over the theme, so these run the theme's own scripts and dev dependencies.
