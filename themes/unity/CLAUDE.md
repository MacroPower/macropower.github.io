# CLAUDE.md

A standalone Hugo theme that renders a personal site as the Ubuntu 14.04 Unity desktop. Hugo partials server-render everything, `assets/unity/css/main.css` styles it, and the TypeScript modules under `assets/unity/js/` add behavior to the rendered DOM. Hugo Pipes bundles the TypeScript at site build time, so this directory has no build step of its own. README.md documents the surface a consuming site configures, and its Development section lists the commands.

## Topics

This file holds the rules for every change. The files under `docs/` hold the rules for one area each. Before you change an area, read its file. Do not read the files of the areas that your change does not touch.

| File | Read it before you change |
| --- | --- |
| [docs/css.md](docs/css.md) | `main.css`, its tokens and recipes, the fonts, the browser floor, or `head/css.html` |
| [docs/colors.md](docs/colors.md) | A color, a gradient, a scrolling surface, a range slider, the dark scheme, or an accent preset |
| [docs/accessibility.md](docs/accessibility.md) | A focus ring, a control or state in `main.css`, a hit area, an animation, or a scroll that a script starts |
| [docs/direction.md](docs/direction.md) | A left or right in CSS, a directional glyph, Left and Right keys, the language menu, or markup that shows a name from the site |
| [docs/i18n.md](docs/i18n.md) | A string that a visitor sees, or `i18n/en.toml` |
| [docs/layouts.md](docs/layouts.md) | A template under `layouts/`, a page, a page bundle, an icon, the share metadata, or an `extend-*` hook |
| [docs/site-values.md](docs/site-values.md) | A template that reads params, menus, front matter, or data, or that renders a URL, or the `markup` or `taxonomies` of `hugo.toml` |
| [docs/markdown.md](docs/markdown.md) | A render hook, a shortcode, a content image, or the feed |
| [docs/scripts.md](docs/scripts.md) | A module under `assets/unity/js/`, an event, a dialog, or the data that a template passes to a script |
| [docs/top-panel.md](docs/top-panel.md) | The top panel, its indicators, the HUD, the Dash's app tiles, a keyboard shortcut, or the keys of the post list or the projects grid |
| [docs/terminal.md](docs/terminal.md) | The home terminal under `assets/unity/js/shell/` |
| [docs/studio.md](docs/studio.md) | The Studio, `daw.ts`, `audio.ts`, or the playlist |
| [docs/tests.md](docs/tests.md) | A test, `scripts/build-sites.ts`, `exampleSite/`, or `biome.json` |
| [docs/packages.md](docs/packages.md) | A package file, a tsconfig file, the minimum Hugo version, an installation step or the Configuration example in README.md, a vendored library, a font file, or a script under `scripts/` |
| [docs/releasing.md](docs/releasing.md) | The version of the theme, for a release |

Put each new rule in the file of its area, and put a rule here only when every change must follow it. Do not list each case in which a test fails, because the test reports it. State the rule and name the test.

## Rules

- A bare site with no params, menu, or data files must keep building, so guard every optional read. `npm run test:sites` builds the example site and a set of small sites with warnings fatal.
- A site needs only Hugo, in either edition. Do not add anything that needs Node, npm, Dart Sass, or the extended edition at site build time.
- Every asset the theme owns lives under `assets/unity/`, and every partial under `layouts/_partials/unity/`, so a site's own `assets/css/main.css` or `_partials/head.html` never replaces one. Keep new files there. The `extend-*` partials are the only ones outside it, because they are the site's hooks. Outside `assets/unity/`, the theme reads only files that belong to the site, such as the `assets/css/custom.css` hook, the MIDI files under `assets/midi/`, and the paths that a site's content and params name. The `clash` site in `scripts/build-sites.ts` checks that a site's own assets and partials leave the theme's in place.
- Two builds of the same site write identical files, and the `example` site in `scripts/build-sites.ts` builds twice to check it. Never render a `math.Counter` value, because its order changes with Hugo's concurrent rendering. Never render the build's time of day either. Render such a value empty and let a script fill it, as the clock indicator does.
- The theme renders no inline script, event handler, style element, or style attribute, so it runs under a Content Security Policy without `'unsafe-inline'`. Keep it that way. `npm run test:sites` fails on each one in the HTML of any site that it builds, and `npm run test:browser` fails on each one that the browser blocks on the example site. A template branch that no test site renders has no check, so add a site to `scripts/build-sites.ts` that renders it. Put the styles of a no-JavaScript fallback in `main.css` under `@media (scripting: none)`.
- Every selector is prefixed `up-`. Every custom property is prefixed `--up-`, including the ones the scripts set with `style.setProperty`.
- Each script module selects its root by a `data-*` attribute and no-ops when the attribute is absent. tsc does not check the DOM, so it misses a renamed `data-*` attribute, `up-` class, or `--up-` custom property that a module reads or sets. Grep `assets/unity/js/` before renaming anything in a partial or in `main.css`. The larger partials list the attributes their module reads in a header comment.
- Every string a visitor sees comes from `i18n/en.toml`, in templates and in scripts. The home terminal's output is the exception.
- Desktop state, such as open windows and the Preferences choices, lasts until the next page load. Only the terminal's command history and the dark mode choice persist, in `localStorage`. Keep other state out of browser storage.
- `CHANGELOG.md` follows Keep a Changelog. Every change that a site owner can observe gets an entry under `[Unreleased]` in the commit that makes it. Every change that a site must act on goes under Changed with the step to take.
