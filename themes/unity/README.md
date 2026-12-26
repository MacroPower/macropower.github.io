# unity

A personal-site Hugo theme styled after the Ubuntu 14.04 Unity desktop. Your pages render inside a draggable desktop window under a top panel with working indicator menus and a launcher dock, and the home page is an interactive terminal.

![The home terminal inside the Unity desktop](https://raw.githubusercontent.com/MacroPower/macropower.github.io/main/themes/unity/images/screenshot.png)

**Demo:** [jacobcolvin.com](https://jacobcolvin.com), or run the bundled [example site](#example-site).

## Features

- **Home terminal.** An xterm.js shell with a bash-like parser (pipes, redirections, globbing, command substitution, arithmetic), a writable virtual filesystem seeded from your content, and about 60 commands. It has tab completion, history, and a neofetch banner built from your site params. A differential test suite checks the shell core against real bash. A site that prefers a plain home page can switch the terminal off.
- **Desktop chrome.** Top panel menus and indicators, launcher dock, Dash search (Super), HUD menu search (Alt), lock screen, NotifyOSD bubbles, and a trash window. The HUD, the lock screen, and the Trash each switch off with one param, and another picks the panel's indicators and their order.
- **Blog.** A Nautilus-style post list with filtering, sorting, search, category and series lenses, a focused post reader, and a posts-only RSS feed.
- **Projects page.** An icon-grid file manager over a YAML data file or your GitHub repositories, with drag-to-reorder, rubber-band selection, and a preview pane.
- **CV page.** An Evince-style PDF viewer (vendored pdf.js) with thumbnails, zoom, and print and source actions.
- **Solitaire page.** Klondike on a pixel-art table with synthesized sound, undo, hints, auto-complete, and a keyboard cursor that plays every move. The rules are a tested, DOM-free module.
- **Translations.** Every label, dialog, and notification goes through Hugo's i18n, and a string your translation lacks falls back to your default language or to English rather than showing empty. Dates and the calendar follow the page's language, and a multilingual site gets a language indicator in the top panel. On a right-to-left language, the top panel and every window mirror, and the launcher stays on the left edge. Rows of menus, tiles, and projects run from right to left, so the Left arrow key moves to the next item. The shell prompts and the home terminal still read left to right there. Each title, tag, or other name in the desktop's panels, menus, titlebars, lists, launcher, Dash, HUD, dialogs, and notifications takes the direction of its first letter.
- **Markdown.** Heading anchors, GitHub-style alerts, build-time MathML math, and responsive images.
- **Accessibility and print.** A skip link, real landmarks, keyboard focus that follows each window, and a print stylesheet that puts a post on plain paper without the desktop. Focus rings, selections, and window edges stay visible in Windows contrast themes and other forced colors, and the focused window's titlebar fills with the system's highlight color. When a visitor's system asks for more contrast, each accent highlight behind white text, such as a selected row or a primary button, darkens so the text contrasts 4.5:1 or more. Each window's close, minimize, and maximize buttons respond to a click or tap anywhere in a 24px square around the button. When a visitor's system asks for reduced motion, or the visitor turns on Reduce motion in Edit > Preferences, the desktop stops its animations, transitions, and smooth scrolling.
- **Dark mode.** Every window and dialog turns dark, toolbars and buttons included, when a visitor's system prefers a dark color scheme. A sun button in the top panel flips the windows between light and dark, and the browser remembers the visitor's choice across pages and visits. The desktop around the windows keeps its colors, and printed posts stay on white paper.
- **Content Security Policy.** The theme renders no inline script, style element, or style attribute, so its pages run under `script-src 'self'` and `style-src 'self'`. See [Customizing](#customizing) for the one exception.
- **Extras.** A sponsors page, an icon vault, Spotify and YouTube shortcodes, and Open Graph, Twitter, and JSON-LD metadata. The theme hosts its own Ubuntu fonts, and a MIDI synth "Studio" plays your site's MIDI files from the sound indicator.

Hugo partials server-render everything, and Hugo's built-in esbuild bundles the TypeScript and the stylesheet, so a site needs nothing but Hugo: no Node, npm, or Dart Sass. Each page loads only the bundles it uses. Desktop state is session-only, so a reload gives you a fresh desktop. The browser keeps only the home terminal's history and the dark mode choice.

## Requirements

- Hugo 0.165.0 or later. Before Hugo 0.170.0, which merged the two editions, the standard edition works.
- Git and Go 1.18 or later, if you install the theme as a Hugo module.
- A visitor's browser must be at least Chrome 115, Edge 115, Firefox 121, Opera 101, or Safari 16.4 on macOS or iOS.

## Installation

The theme lives under `themes/unity` in the [macropower.github.io](https://github.com/MacroPower/macropower.github.io) repository and carries its own `go.mod`, so Hugo can import it directly from that path. A Hugo module is the recommended route.

Before each update, read the [changelog](https://github.com/MacroPower/macropower.github.io/blob/main/themes/unity/CHANGELOG.md). It lists what changed in the theme and the steps that your site takes to follow each change.

### Hugo module

```bash
hugo mod init github.com/you/yoursite
```

```toml
# hugo.toml
[module]
  [[module.imports]]
    path = "github.com/MacroPower/macropower.github.io/themes/unity"
```

```bash
hugo mod get -u
```

Run `hugo mod get -u` again to update. The command moves your site to the newest `themes/unity/vX.Y.Z` tag, or to the latest commit on `main` while the theme has no tag. To follow unreleased changes, update with `hugo mod get github.com/MacroPower/macropower.github.io/themes/unity@main` instead. To return to the newest tag, run the same command with `@latest` in place of `@main`.

The theme does not add Node packages to `hugo mod npm pack`, so a site that runs it to install another module's packages, such as Tailwind CSS, installs nothing for the theme.

Hugo ignores the theme's `hugo.toml` when your import sets `ignoreConfig = true`, so the build loses the theme's `module.mounts` and fails. Copy each `[[module.mounts]]` entry from the theme's `hugo.toml` into a `[[module.imports.mounts]]` entry under your import. The theme's list mounts `i18n` a second time, at `assets/unity/i18n`, so Hugo's default mounts do not cover it.

### Git submodule

Git cannot add one directory of a repository as a submodule, so add the whole repository and point `theme` at the theme inside it:

```bash
git submodule add https://github.com/MacroPower/macropower.github.io themes/macropower
```

```toml
# hugo.toml, above the first [table]
theme = "macropower/themes/unity"
```

Put `theme` above every table header in `hugo.toml`, because TOML reads a key that follows a header as part of that table.

The submodule checks out the whole site repository, including its posts and images, not only the theme. Run `git submodule update --remote` to update, then commit `themes/macropower` to record the new revision. A plain `git clone` of your site leaves `themes/macropower` empty. Clone it with `--recurse-submodules`, and set your CI's checkout to fetch submodules.

### Copy

A sparse clone fetches only the theme's files, not the rest of the site around it:

```bash
git clone --depth 1 --filter=blob:none --sparse https://github.com/MacroPower/macropower.github.io /tmp/mp
git -C /tmp/mp sparse-checkout set themes/unity
cp -r /tmp/mp/themes/unity themes/unity
```

```toml
# hugo.toml, above the first [table]
theme = "unity"
```

To update a copy, delete `themes/unity` and copy the theme again from a fresh sparse clone.

## Configuration

`exampleSite/hugo.toml` documents every option with comments. Its `theme = "unity"` line finds the theme only at `themes/unity`, where the [Copy](#copy) route puts it. Leave that line out of a site that installs the theme another way.

Add this short version to the `hugo.toml` from [Installation](#installation), which already loads the theme through the `[[module.imports]]` entry or the `theme` line that your route shows:

```toml
baseURL = "https://example.org/"
title   = "Jane Doe"

# The blog section. Without it, Hugo picks the section with the most
# pages, which might not be the blog.
mainSections = ["posts"]

# Take the theme's taxonomies and Markdown settings (see Site settings).
[taxonomies]
  _merge = "deep"

[markup]
  _merge = "deep"

[params]
  description = "Jane Doe's personal site."

  [params.author]
    name     = "Jane Doe"
    email    = "jane@example.org"
    jobTitle = "Software Engineer"   # terminal banner "title" row
    focus    = "Distributed Systems" # focus line under it
    # born = "1990-01-31"  # banner uptime = your age; else site age

  [[params.social]]
    name = "github"
    url  = "https://github.com/jane"

[menu]
  [[menu.main]]
    identifier = "blog"
    name       = "Blog"
    pageRef    = "/posts"
    weight     = 2
```

The theme also reads two of Hugo's own settings. `copyright` takes Markdown, such as a link to your posts' license, and shows under each post and as plain text in each feed. `services.rss.limit` caps how many posts a feed lists.

### Site settings

Hugo merges a theme's `taxonomies` and `markup` into a site only when the site sets `_merge = "deep"` on its own table, as the configuration example does. The theme's own configuration cannot set `_merge` for you. Keys your site sets win over the theme's.

- `[taxonomies]` with `_merge` declares the theme's `categories` and `series` taxonomies, which back the blog's Places and Series lenses, in place of Hugo's default `categories` and `tags`. Add `tag = "tags"` beside `_merge` to keep tags. A site that merges the theme's taxonomies cannot remove any of them.
- `[markup]` with `_merge` turns on [math](#markdown) and highlights code with classes instead of style attributes, so highlighted code passes a [Content Security Policy](#customizing). With or without `_merge`, highlighted code takes its colors from your `markup.highlight.style`, light or dark. Colors the style does not set fall back to the window's. Code that Hugo does not highlight, such as a fence without a language or an indented block, shows light text on a dark block.

With `_merge` set, Hugo merges `markup` from every theme and module a site imports. A site that imports a module it does not trust copies the `[markup]` keys from the theme's `hugo.toml` instead of setting `_merge`.

The theme does not set these, so set them in your site:

- `mainSections` names the blog section. Without it, Hugo picks the section with the most pages.
- `enableRobotsTXT = true` publishes the theme's `robots.txt`, which points crawlers at the sitemap under the file name that `[sitemap] filename` sets. On a multilingual site that serves every language from one host, it names the sitemap index, which names each language's sitemap. It does not name a sitemap when the site disables the `sitemap` kind.
- `[build] noJSConfigInAssets = true` stops Hugo from writing an `assets/jsconfig.json` into your site each time it bundles the theme's scripts. Leave it unset if your editor reads that file.

### Params

| Param | Default | Purpose |
| --- | --- | --- |
| `description` | | `<meta name="description">` and the RSS channel description. Without it, a feed's description reads "Recent posts on" and the site's title, or the home page's title on a site without one. |
| `images` | | Default share image for Open Graph and Twitter cards. See [Content](#content) for how the theme sizes it. |
| `imageAlt` | | Alt text for the default share image. |
| `themeColor` | | Emitted as `<meta name="theme-color">`. |
| `repoUrl` | | An `http` or `https` address that Help > View source links. View source shows only when this is set. Any other value makes the build warn, and the Help menu leaves out View source. |
| `author.name`, `author.email` | the site's title, or the home page's title on a site without one | The banner name, JSON-LD author, and the Messages indicator's Compose target. A plain string `author = "Jane Doe"` sets the name. |
| `author.jobTitle`, `author.focus` | | The terminal banner's title row and the focus line under it. `jobTitle` is also the home page's JSON-LD `jobTitle`. |
| `author.born` | | A date such as `1990-01-31` that makes the banner's uptime your age. Otherwise the uptime counts from your oldest page with a date, or shows 0 days when no page has one. A value that is not a date warns. |
| `social` | | A list of `{name, url, short}`, or a table of `name = "url"` pairs. Rows in the banner, links in JSON-LD, and `rel="me"` links on the home page, which Mastodon and IndieAuth read to verify the profiles. A `github` entry also backs the sponsors button. Every entry on GitHub, GitLab, Codeberg, Bitbucket, or sourcehut gets a link in the projects sidebar. A `twitter` or `x` entry names the account in the `twitter:site` card metadata. An entry with a `javascript:`, `vbscript:`, or `data:` url drops out, and the build warns. |
| `desktop.accent` | the first preset, `orange` | The accent preset each page starts with, named by its key under `desktop.accents`. Visitors can switch it in Edit > Preferences. |
| `desktop.accents` | `orange`, `green`, `aubergine`, `blue` | The accent presets that Edit > Preferences offers. See **Accent colors** under [Customizing](#customizing). |
| `desktop.wallpaper` | the aubergine gradient | An image that covers the desktop and the lock screen, given as a path under `assets/` or `static/` or as a URL. A `--up-wallpaper` that your `custom.css` sets beats it. |
| `desktop.fontPreload` | `true` | `false` stops the pages from preloading the theme's Ubuntu fonts. See **Colors and fonts** under [Customizing](#customizing). |
| `desktop.darkMode` | `true` | `false` keeps windows and dialogs light for every visitor and removes the dark mode button from the top panel. See **Colors and fonts** under [Customizing](#customizing). |
| `desktop.label` | your name and a version line | The lines of the desktop's corner watermark. A list or one line. An empty list or `false` removes it. |
| `desktop.trash` | six joke files | The names in the Trash window. A list or one name. A trailing slash marks a folder. `false` removes the Trash. |
| `desktop.lock` | `true` | `false` removes the lock screen and the Lock and Log Out actions. |
| `desktop.hud` | `true` | `false` removes the HUD and its Alt tap, which some keyboard and screen reader users rely on for the browser's own menus. |
| `desktop.indicators` | `messages`, `network`, `sound`, `battery`, `scheme`, `clock`, `user` | The top panel's indicators, in order. A list or one name. Without `messages`, the panel loses its Compose and Subscribe actions. Without `scheme`, the panel loses its dark mode button, and the windows follow the visitor's system. Without `sound`, the panel loses the Studio's player, but the Dash still opens the Studio. A multilingual site's language badge comes before the list. |
| `desktop.user`, `desktop.host` | the first word of `author.name` in lowercase, `unity` | The owner's login on the lock screen, the user menu, the Trash, and the post sign-offs. A site without a title or an `author.name` logs in as `user`. |
| `desktop.hotspot` | `personal-site` | The network name the network indicator's hotspot broadcasts. |
| `desktop.networks` | three access points | The network indicator's access points, of which the first starts connected. An entry is a name or a `{name, mono}` table, and one name also works in place of the list. |
| `blog.dateFormat`, `blog.listDateFormat` | `:date_medium`, `2006-01-02` | Date formats in the post reader and post list. `blog.dateFormat` also titles a post without a title. Hugo's `:date_medium` follows the page's language. |
| `blog.readingTime` | `true` | Shows "N min read" in the post reader. |
| `blog.toc` | `false` | Opens each post with a table of contents when it has two headings or more. A post's `toc` front matter overrides it. |
| `blog.feedFullContent` | `false` | Puts each post's whole body in the RSS feed instead of its summary. |
| `blog.taxonomies.category`, `blog.taxonomies.series` | `categories` or `tags`, `series` | The taxonomies behind the blog's Places and Series lenses and the post chips. Without `category`, the blog reads `categories`, or `tags` on a site that has tags and no categories. |
| `home.layout` | `terminal` | `page` renders the home's content in a plain window instead of the terminal. The Dash then lists the home page as Home, and the keyboard shortcuts dialog leaves out the terminal's keys. |
| `terminal.user`, `terminal.host` | `user`, host of `baseURL` | The guest login a visitor gets in the home terminal. |
| `terminal.motd` | | A login message that the home terminal prints under its banner, as one string or a list of lines. `/etc/motd` in the terminal holds it too. The banner scrolls out of view when the message has more than one line. |
| `projects.github` | | A GitHub account whose public repositories fill the projects page when the site has no `data/projects.yaml`. |
| `projects.minStars`, `projects.minForks`, `projects.recentMonths` | `100`, `6`, `6` | The thresholds behind the projects sidebar's Starred, Forks, and Recent filters. |
| `projects.exclude` | | Names of projects to leave out of the projects page and the Dash, whether they come from `data/projects.yaml` or `projects.github`. A list or one name. The match ignores case. |
| `projects.languages` | every language | The languages to keep, such as `["Go", "Rust"]`. A project in any other language, or without one, drops out. The match ignores case. |
| `projects.requireDescription` | `false` | `true` leaves out every project without a description. |
| `studio.playlist` | `assets/midi/*.mid` and `*.midi`, by file name | MIDI files under `assets/` that the Studio plays, in order. An entry is a path or a `{path, title}` table, and one path also works in place of the list. A track without a title shows as "Track N". |

### Menu

`menu.main` drives the launcher dock, the Dash's Applications category, the File menu, and the panel's navigation actions. Home is implicit and always first, and an entry with the identifier `home` changes the Home tile instead of adding one. Point an entry at a page with `pageRef`, which follows the page's permalink and language, or at any other address with `url`. Known identifiers (`cv`, `blog`, `posts`, `projects`, `sponsors`, `icons`, `solitaire`, `about`) get fitting icons and keywords automatically. Each entry's `[menu.main.params]` accepts these keys:

| Param | Default | Purpose |
| --- | --- | --- |
| `icon` | by identifier, or a generic window | An SVG under `assets/unity/icons/`, named without `.svg`, such as `launcher/cv`. Your site can add its own icons there. |
| `match` | `"prefix"`, or `"exact"` for Home | How the entry's tile finds the current page. `"exact"` matches only the entry's own URL, and `"prefix"` also matches every URL under it. |
| `kw` | by identifier, or the lowercased name | The words that the Dash search matches. |
| `dashLabel`, `dashIcon` | the entry's name and `icon` | The Dash tile's label and icon. |
| `launcher` | `true` | `false` keeps the page off the dock and out of the File menu. `"running"` docks the page only while it is open. |
| `dash` | `true` | `false` keeps the page out of the Dash. |

A `url` with a scheme, such as `https:`, `mailto:`, or `tel:`, passes through. A `javascript:`, `vbscript:`, or `data:` url drops its entry, and the build warns. Any other `url` resolves under your `baseURL` and the language's prefix, so on a site at `https://example.org/sub/`, `/files/` leads to `/sub/files/`, and to `/sub/de/files/` on the German pages. A `url` that already starts with the `baseURL`'s path, such as `/sub/files/`, resolves the same way, and `/sub` leads to the language's home page. An entry whose `pageRef` finds no page in a language, and that sets no `url`, drops out of that language's desktop, and the build warns. List `unity-menu-unresolved` in `ignoreLogs` to silence that warning, for example on a multilingual site that leaves a page untranslated.

The launcher, the Dash, and the HUD show each `icon` as an image file that the browser caches across pages. Images cannot use the page's CSS or another file's ids, so every icon you add must draw everything it shows itself. Icons that paint with `currentColor` render inline instead, so they take the color of the text around them.

`menu.help` adds links to the end of the top panel's Help menu, ordered by weight. It suits pages that every page must reach but the dock should not hold, such as a privacy notice or an imprint. Its entries resolve `pageRef` and `url` the same way as `menu.main`, and the HUD finds them like any other menu row. An entry whose `pageRef` names no page in the current language stays out of that language's Help menu.

```toml
[[menu.help]]
  name    = "Privacy"
  pageRef = "/privacy"
```

## Content

- `content/posts/*.md` are blog posts. `categories` and `series` front matter feed the sidebar lenses, and on a site that has tags and no categories, `tags` takes the place of `categories`. `params.blog.taxonomies` points either lens at another taxonomy. The theme finds the blog section through Hugo's `mainSections`, so `content/blog/` works too. Posts can sit in nested sections such as `content/posts/2024/`, and each section's list shows the posts at any depth below it. A list shows every post and filters and sorts them in the browser, so Hugo's `pagination` settings do not apply. A site without sections has no blog, so its pages render as plain windows, and the keyboard shortcuts dialog leaves out the blog's keys.
- Pages without `title` front matter get a title from the theme. Posts take their date, and other pages take their file name in title case. The home page takes the site's `title`, then the host of `baseURL`.
- Any page accepts `noindex = true`, which asks search engines to skip it and keeps it out of the sitemap, and `slug`, which also names the page's file in the home terminal. `description` and `images` set the page's search and share metadata, and `canonicalURL` points its canonical link at the original of a syndicated post. `locale`, such as `en-GB`, replaces the language's locale in the page's `og:locale` and JSON-LD.
- Without `images`, a bundle image whose name contains `feature`, `cover`, or `thumbnail` is the share image. `imageAlt` gives the first share image its alt text. Share images from the page's bundle or from `assets/` declare their width and height. The theme shares each such image that its Exif orientation turns, such as a phone photo, as an upright copy. It shares each such JPEG, PNG, or WebP image that is wider than 1200 pixels as a copy 1200 pixels wide.
- `content/cv.md` with `layout = "cv"` is the PDF viewer. Front matter: `pdf` (required), `pdfPrintable`, `sourceUrl`. The viewer runs on Chrome 125, Safari 18, Firefox ESR, and later. Older browsers get a link to the PDF.
- `content/sponsors.md` with `layout = "sponsors"` renders cards from `data/sponsors.yaml`. Each entry has `name`, `url`, and an optional `avatar`. The "Become a sponsor" button points at `sponsorUrl` from the page's front matter, or else at GitHub Sponsors for your `github` social entry. A `url`, `avatar`, or `sponsorUrl` that is not a full address resolves to a file in the page's bundle, then a file under `assets/`, then a path under your `baseURL`.
- `content/projects.md` with `layout = "projects"` renders the grid from `data/projects.yaml`, or from GitHub without that file. The `projects.exclude`, `projects.languages`, and `projects.requireDescription` params narrow the list from either source. On a site without a page of that layout, the keyboard shortcuts dialog leaves out the grid's keys.

  Each entry in `data/projects.yaml` takes a `name`, which is required, and any of `description`, `language`, `stars`, `forks`, `updated`, `topics`, `url`, and `license`. `topics` takes a list of words, and `license` takes a name such as `MIT`. The preview pane shows each key that an entry sets and links its `url`, and the sidebar's Starred, Forks, and Recent filters read `stars`, `forks`, and `updated`. `updated` takes a date such as `2024-05-20`, and a value that is not a date warns and leaves the project without one. Any language name works. The theme draws its own emblem for Go, Python, TypeScript, JavaScript, Rust, Shell, C, HTML, Ruby, and Lua, and a generic one for the rest.

  Without that file, set `params.projects.github` to your GitHub account, and the build fetches up to 100 of its public repositories with a language, skipping forks and archived ones. Set the `HUGO_GITHUB_TOKEN` environment variable to lift the GitHub API's rate limit for anonymous requests. Hugo's cache serves the list for the rest of the day the build fetched it, so the first build of each day needs the network. When that request fails or takes more than 10 seconds, the build warns and the page shows no projects.
- `content/solitaire.md` with `layout = "solitaire"` is the solitaire table. The terminal's `solitaire` command opens the first page with that layout. On a site without such a page, the keyboard shortcuts dialog leaves out the table's keys.
- `content/icons.md` with `layout = "icons"` is the icon vault, a copy-to-clipboard catalogue of every SVG the theme ships.
- `assets/midi/*.mid` files are the Studio's playlist. The theme ships none, and a site without any gets no Studio, so its pages load a smaller script without the Studio's code.
- Any other top-level page renders in a plain window and appears in the terminal's filesystem, where `cat` prints its markdown.
- `content/_index.md` titles the home page, and its body becomes `~/README.md` in the terminal. Without a body, the terminal writes its own welcome there.

`hugo new posts/my-post.md` uses the theme's `archetypes/posts.md`. For a blog section with another name, copy that file to `archetypes/<section>.md` in your site.

### Markdown

The theme's render hooks extend Hugo's Markdown:

- **Links and images.** A relative link or image resolves to a page, then a file in the page's bundle, then a file under `assets/`, so `[intro](other-post.md)` and `![](photo.jpg)` beside an `index.md` both work. A root-relative path that matches none of them, such as `/files/cv.pdf`, resolves under your `baseURL`, so it keeps working on a site served from a subdirectory. Images Hugo can read get a width and height. Browsers load a WebP copy of each JPEG or PNG image when WebP makes it smaller, and Hugo encodes the copies with your site's [`[imaging.webp]` settings](https://gohugo.io/configuration/imaging/#webp). Feeds get absolute URLs and the original images, and an alert becomes a plain blockquote led by its title.
- **Headings.** Every heading ends with a `#` link to itself, which shows on hover. Feeds get the plain heading.
- **Alerts.** GitHub-style alerts render as info bars. The types are `NOTE`, `TIP`, `IMPORTANT`, `WARNING`, and `CAUTION`, text after the marker replaces the title, and a `+` or `-` after the type makes the alert collapsible, open or closed:

  ```markdown
  > [!WARNING]- Read this first
  > The alert starts collapsed.
  ```

- **Math.** On a site that merges the theme's `markup` (see [Site settings](#site-settings)), TeX between `\(` and `\)` renders inline, and TeX between `\[` and `\]` or between `$$` and `$$` renders as a block. The build renders it to MathML, so math does not need a script or stylesheet.

### Shortcodes

The `spotify` shortcode embeds a Spotify player. It takes a `type`, which is `album`, `track`, `playlist`, `artist`, `episode`, or `show`, and the item's Spotify `id`, either by name or as the first two positional arguments. The optional `width` and `height` take whole pixels, and any other value, such as a percentage, fails the build. Without a `width`, the player fills its column, and `height` defaults to 380.

```markdown
{{< spotify type="album" id="4aawyAB9vmqN3uQ7FjRGTy" >}}
```

The theme's `youtube` shortcode replaces Hugo's. It takes the same arguments as [Hugo's](https://gohugo.io/shortcodes/youtube/) and follows your `privacy.youtube` settings, but it sizes the player to 16:9 from the theme's stylesheet instead of style attributes. A `class` argument replaces the class that sizes the player, so give your class a size in `custom.css`.

The Spotify player always loads from open.spotify.com, which sets cookies of its own. Unless your site sets `privacy.youtube.privacyEnhanced`, the YouTube player loads from www.youtube.com, which sets cookies of its own too.

In feeds, each player becomes a link to the same item on Spotify or YouTube, because a feed reader shows a player without the theme's stylesheet.

## Customizing

- **Extra CSS.** Add `assets/css/custom.css` to your site. The theme keeps its own rules in cascade layers and builds yours in after them with no layer, so your rules beat the theme's whatever their specificity. Theme declarations marked `!important` still win. Your file goes through the same `css.Build` pass as the theme's stylesheet, so it can use native nesting and `@import` other files. A bare path such as `@import "fonts.css"` resolves beside `custom.css` in your site's `assets/css/` first, then from `assets/`. An `@import url(...)` of an external stylesheet, such as a web font's, lands at the top of the built stylesheet, where browsers load it. Every theme selector is prefixed `up-`, and every custom property is prefixed `--up-`.
- **Colors and fonts.** Custom properties on `:root` hold the theme's colors and font stacks. Set one in `custom.css` to change everything it paints. Leave the theme's other custom properties alone, because they are internal.

  | Property | Default | Paints |
  | --- | --- | --- |
  | `--up-wallpaper` | The aubergine gradient, or the image that `params.desktop.wallpaper` names | The desktop and the lock screen. It takes any `background` value. |
  | `--up-panel-grad-1`, `--up-panel-grad-2` | `#3F3D3A`, `#252423` | The top panel, as a gradient from top to bottom. |
  | `--up-chrome-1`, `--up-chrome-2` | `#3F3D3A`, `#2A2825` | The titlebar of the focused window and of every dialog, as a gradient. |
  | `--up-chrome-inactive-1`, `--up-chrome-inactive-2` | `#4D4A47`, `#3B3835` | The titlebar of an unfocused window, as a gradient. |
  | `--up-content-bg` | `#F6F5F4` | The body of each window and dialog, and the cards, fields, and code inside them. |
  | `--up-content-fg` | `#2E2B28` | Text in windows and dialogs. |
  | `--up-content-muted` | `#6B6764` | Secondary text, such as dates, counts, and hints. |
  | `--up-content-line` | `#D8D5D2` | Borders and rules in windows. |
  | `--up-link` | `#2B4E8E` | Links in posts, pages, and dialogs. |
  | `--up-sidebar-bg` | A light gray gradient | The sidebar of the blog and of the CV viewer. It takes any `background` value. |
  | `--up-terminal-bg` | `#1F0E1A` | The home terminal's translucent backdrop, and the home page's list of links while one of them holds keyboard focus. |
  | `--up-font-sans` | Ubuntu, then the system's sans-serif font | The desktop's text. |
  | `--up-font-mono` | Ubuntu Mono, then the system's monospace font | The terminal, code, and other monospaced text, the Studio's piano roll included. |

  The build resolves each `url()` in `custom.css` the way it resolves an `@import` and publishes the file, so keep a wallpaper image under your site's `assets/`, such as beside `custom.css`. Load a web font with an `@font-face` rule or an `@import url(...)` in the same file. Every page preloads the theme's regular Ubuntu face, and the home terminal also preloads regular Ubuntu Mono, whatever the font properties hold. When your properties name other fonts, set `fontPreload = false` under `[params.desktop]`, so browsers do not download the theme's faces. Browsers then download a theme face only for text that still uses it.

  ```css
  :root{
    --up-wallpaper:url("wallpaper.jpg") center/cover;
    --up-font-sans:"Fira Sans",system-ui,sans-serif;
    --up-font-mono:"Fira Mono",ui-monospace,monospace;
  }
  ```

  Under the dark scheme, the theme gives `--up-content-bg`, `--up-content-fg`, `--up-content-muted`, `--up-content-line`, `--up-link`, and `--up-sidebar-bg` dark values. It also darkens the toolbars and buttons inside each window to match. The dark scheme applies when `<html>` carries `data-up-scheme="dark"`. A script in `<head>` sets the attribute before the first paint, from the visitor's choice in the top panel or else from the system's preference. Without JavaScript, the windows stay light. Each value that your `custom.css` sets on `:root` beats the theme's dark value too, so when your site changes those properties, set their dark values as well:

  ```css
  :root[data-up-scheme="dark"]{--up-content-bg:#1B1D21;--up-content-fg:#ECEEF1;}
  ```

  Set `darkMode = false` under `[params.desktop]` to keep the light windows for every visitor instead. Your `markup.highlight.style` colors highlighted code under both schemes. Dark styles suit a dark window, and light styles show a light block there.

  The top panel and the home terminal declare `color-scheme: dark`, so the browser draws their scrollbars and form controls dark. If your site paints either one light, set `color-scheme: light` on `.up-top-panel` or `.up-neofetch` in `custom.css`. The windows and dialogs declare `color-scheme: dark` under the dark scheme. If your site sets a dark `--up-content-bg` and a light `--up-content-fg` for every visitor, also set `color-scheme: dark` on `.up-window-body` and `.up-dialog`. The browser then draws the scrollbars and form controls in windows and dialogs dark under the light scheme too.
- **Accent colors.** The accent paints highlights, such as selected text, menu rows under the pointer, primary buttons, progress bars, and focus rings. Edit > Preferences offers a swatch for each preset under `params.desktop.accents`, and `params.desktop.accent` names the preset each page starts with. The theme defines `orange`, `green`, `aubergine`, and `blue`. Your site adds a preset with a table of its own and removes one by setting it to `false`:

  ```toml
  [params.desktop]
    accent = "brand"
    accents.green = false

  [params.desktop.accents.brand]
    color  = "#0E8420"
    label  = "Brand"
    weight = 5
  ```

  | Key | Default | Purpose |
  | --- | --- | --- |
  | `color` | | The accent. A preset without one warns and drops out. |
  | `light` | `color` mixed with 15% white | A lighter shade, for the swatch, hover states, and the top of each highlight gradient. Accent text in windows and dialogs, such as a link under the pointer, mixes it half and half with `--up-content-fg`. |
  | `lighter` | `color` mixed with 60% white | The lightest shade, for accent text, marks, and focus rings on the dark surfaces, such as the top panel's menus and the titlebars. |
  | `dark`, `darker` | `color` mixed with 20% and 36% black | Darker shades, for the bottom of each gradient, pressed buttons, and borders. |
  | `label` | The translated `accent_<name>` string for the theme's presets, and the name for yours | The swatch's tooltip and its name for screen readers. |
  | `weight` | | The swatch order, lowest first. Presets without a weight follow, by name. The theme's presets weigh 10, 20, 30, and 40. |

  Focus rings on the light window surfaces paint `color`, so give it a contrast of 4:1 or more with white. Under the dark scheme, those rings paint `lighter`. White text and the focus ring of a selected row sit on `light`, so give it 3:1 or more. When a visitor's system asks for more contrast, that white text sits on `dark` or `darker` instead, so give both a contrast of 4.5:1 or more with white. Accent text in the top panel's menus paints `lighter`, so give it a contrast of 4.5:1 or more with `#2A2825`, the lightest color of the menus' background. Give it 3:1 or more with `#4D4A47`, the lightest color of a titlebar, because focus rings, icons, and the battery and volume bars paint it too. The default `lighter` keeps both for every `color`.

  Hugo merges your presets into the theme's key by key, so a built-in preset whose `color` your site changes keeps the theme's other shades. Add a preset of your own instead. Do not set `--up-accent` or its shades in `custom.css`, because a value there beats every preset, and Edit > Preferences stops changing it.
- **Extra head or body markup.** Add `layouts/_partials/extend-head.html` or `layouts/_partials/extend-footer.html` to your site. The theme renders the first at the end of `<head>` and the second just before `</body>`. `window.uiDialog` takes the dialog options that the **Script API** entry lists. A script raises a notification bubble by dispatching an `up:notify` event on `window`:

  ```js
  window.dispatchEvent(new CustomEvent("up:notify", {
    detail: { summary: "Saved", body: "Your draft is safe.", icon: "info" },
  }));
  ```

  The detail takes a `summary`, which is required, and an optional `body`, `icon`, and `timeoutMs`. `icon` names one of the theme's glyphs, `info`, `warning`, `question`, `success`, `volume`, `volume-muted`, `network`, `battery`, `heart`, `lock`, `terminal`, or `music`, or a freedesktop icon name for one of them, such as `dialog-information`. Any other name shows no icon. `timeoutMs` sets how long the bubble shows, between 1000 and 20000 milliseconds, inclusive, and defaults to 5000.

  The theme's deferred scripts load just before `extend-footer.html`. Browsers run deferred and module scripts in document order, so each script's hook and tag decide whether it runs before or after the desktop starts:

  | Script tag | In `extend-head.html` | In `extend-footer.html` |
  | --- | --- | --- |
  | Without `defer`, `async`, or `type="module"` | Before | Before |
  | With `defer` or `type="module"` | Before | After |
  | With `async` | Before or after | Before or after |

  A script that runs before the desktop starts waits for the `up:ready` event on `document` before it calls `window.uiDialog` or dispatches `up:notify`. A script that runs after the desktop starts, such as the one in the **Script API** example, never receives the event. Such a script first checks for the `up-ready` class on `<body>`, which the theme sets just before the event. It waits for the event only when the class is missing. An `async` script makes the same check, because it might run at either time. `whenReady()` from the Script API makes the same check, so a script that imports it works from either hook with any tag.
- **Script API.** Your site's TypeScript can import the theme's script API from `unity/js/api`, and Hugo's `js.Build` resolves the import from the theme's assets. The other modules under `unity/js/` are internal, so import only `unity/js/api`.

  `notify()` raises a notification bubble and takes the fields of the `up:notify` detail. `dialog()` opens a dialog. Both functions wait for the desktop to start, so a script can call them at any time. `whenReady()` returns a promise that resolves when the desktop has started. The module also exports the event names as `READY_EVENT` and `NOTIFY_EVENT`, and the `UPNotifyDetail`, `UPDialogOptions`, `UPDialogButton`, and `UPDialogIcon` types.

  `dialog()` and `window.uiDialog` take the same options, and every option is optional:

  | Option | Purpose |
  | --- | --- |
  | `title` | The heading over the text, which the titlebar shows too. |
  | `body` | The dialog's text. |
  | `details` | Monospace text in a box under the body, such as an error's output. |
  | `icon` | The glyph beside the text: `info`, which is the default, `question`, `warning`, `error`, `success`, or `none`. |
  | `buttons` | The buttons from left to right, each with an `id`, a `label`, and the optional `primary` and `danger` flags. `primary` paints the button with the accent, and `danger` marks it destructive. Without `buttons`, the dialog shows one Close button whose id is `ok`. |
  | `render` | A function that receives an empty element after the text, where it can add controls of its own. |

  Focus starts on the last button, or on the first button without `danger` when the last one has it. Each call resolves to the id of the button that closed the dialog, or to `null` when Escape or the close button closed it. tsc narrows that result to the ids in the call's `buttons`.

  ```ts
  // assets/js/site.ts
  import { dialog, notify } from "unity/js/api";

  notify({ summary: "Welcome back", icon: "info" });

  document.querySelector("#clear-draft")?.addEventListener("click", async () => {
    const choice = await dialog({
      title: "Clear the draft?",
      icon: "question",
      buttons: [
        { id: "keep", label: "Keep" },
        { id: "clear", label: "Clear", primary: true, danger: true },
      ],
    });
    if (choice === "clear") localStorage.removeItem("draft");
  });
  ```

  ```go-html-template
  {{/* layouts/_partials/extend-footer.html */}}
  {{ with resources.Get "js/site.ts" | js.Build (dict "minify" hugo.IsProduction) | fingerprint }}
    <script defer src="{{ .RelPermalink }}" integrity="{{ .Data.Integrity }}"></script>
  {{ end }}
  ```

  Hugo writes `assets/jsconfig.json` on each build, and it maps imports to the theme's assets wherever the theme lives, whether under `themes/`, in Hugo's module cache, or under `_vendor/`. To type-check your scripts with TypeScript 5.4 or later, extend that file from your site's `tsconfig.json` and run `tsc` after a build:

  ```json
  {
    "extends": "./assets/jsconfig.json",
    "compilerOptions": {
      "lib": ["es2023", "dom"],
      "module": "preserve",
      "moduleResolution": "bundler",
      "strict": true,
      "noEmit": true
    },
    "include": ["assets/js"]
  }
  ```
- **Comments.** Add `layouts/_partials/extend-post.html` to your site. The post reader renders it after each post's body, with the post as its context.
- **Content Security Policy.** The theme renders no inline script, event handler, style element, or style attribute, so its pages work under `script-src 'self'` and `style-src 'self'`, with or without JavaScript. When JavaScript runs, the home terminal needs `style-src 'unsafe-inline'`, because xterm.js adds style elements at runtime.

  Some of Hugo's own templates break that policy. Hugo's Google Analytics tag is an inline script. Hugo's default syntax highlighting writes style attributes. A site that merges the theme's `markup` (see [Site settings](#site-settings)) highlights code with classes instead, and the theme's stylesheet carries the classes for your `markup.highlight.style`. The theme's [`youtube` shortcode](#shortcodes) replaces Hugo's and writes no style attributes. Hugo's `vimeo` shortcode writes style attributes unless you give it a `class`, and its `instagram` shortcode always does.
- **Analytics.** Set `services.googleAnalytics.id` and production builds include Hugo's Google Analytics tag. For any other provider, use `extend-head.html`.
- **Translations.** Copy `i18n/en.toml` to `i18n/<lang>.toml` in your site, translate the values, and put each placeholder such as `{{ .Tag }}` where your language needs it. That covers the desktop's dialogs and notifications too, whose keys start with `js_` and use `{name}` placeholders instead of Go templates. The `kw_` keys hold the words the Dash search matches, so a translation can add words in its own language. The home terminal stays in English, like the bash it imitates.

  A key that your file leaves out shows the string from your default language's file, or the theme's English when that file lacks the key too. The build warns once per language with the keys that fall back to English. The warning names a language only when its key is not English, so `en` and a regional key such as `en-gb` never get it. List `unity-i18n-missing` in `ignoreLogs` to silence it.

  To change one of the theme's English strings, put only its key in your site's `i18n/en.toml`. Every key that your `en.toml` leaves out keeps the theme's English, without a warning. A default language with a regional English key works the same way through its own file, such as `i18n/en-gb.toml`. This file changes the theme's Home label to Start:

  ```toml
  # i18n/en.toml
  [home]
  other = "Start"
  ```
- **Languages.** On a multilingual site, a language badge joins the top panel's indicators. Its menu lists every language and leads to the current page's translation, or to that language's home page when the page has none. On a site that gives each language its own `baseURL`, each row leads to its language's host. The badge shows the first two letters of the language's key under `[languages]`, and `[languages.<lang>.params.desktop] languageBadge` replaces them, so `pt` and `pt-br` can read `Pt` and `Br`.

  The same table can give the language its own `wallpaper`, `accent`, `accents`, and `fontPreload`, and `[languages.<lang>.markup.highlight] style` gives it its own highlight style. Set `[languages.<lang>] direction = "rtl"` for a right-to-left language. The home terminal and the Studio stay left to right, because a shell and a piano roll read left to right in every language. Code blocks and inline code in your Markdown stay left to right too.
- **Panel indicators.** Add `layouts/_partials/unity/indicators/<name>.html` to your site and list `<name>` in `params.desktop.indicators`. The panel is the same on every page, so the theme renders each indicator once per language, with the site as its context. A name with no partial renders nothing and makes the build warn.

  Copy one of the theme's indicators for the markup: a `.up-panel-item` that holds a `.up-indicator` button with `data-panel-trigger`, `data-indicator="<key>"`, and `aria-controls="up-dropdown-<key>"`, and a `.up-dropdown` with `id="up-dropdown-<key>"` and `data-dropdown-for="<key>"`. The dropdown's `data-align` names the edge it shares with the button, `start` or `end`, and the theme's indicators use `end`. The button follows the ARIA disclosure pattern, so it does not set `aria-haspopup`. The panel then opens and closes the dropdown, the HUD searches its `.up-dropdown-row` links, and the arrow keys, Home, and End move through its links and buttons.
- **Favicons.** Drop `favicon.svg`, `favicon.ico`, and `apple-touch-icon.png` into your site's `static/` to replace the theme's.
- **Terminal ascii art.** Override `assets/unity/home/ascii.txt` (the art) and `assets/unity/home/colors.txt` (a color mask with one letter of `O Y G B P C R M` for each character of the art, or a space for no color).
- **Terminal login.** The prompt reads `user@<host of baseURL>`, and so does the terminal's window title, which ends in the working directory, such as `: ~`, or `: ~/posts` after `cd posts`. A `title` in `content/_index.md` replaces the window title, and a `cd` then leaves it unchanged. Set `params.terminal.user` and `params.terminal.host` to change either half of the login.
- **Language emblems.** Copy the theme's `assets/unity/icons/glyphs/lang-symbols.svg` to the same path in your site and add a `<symbol id="lang-<Name>">` to give a project language its own emblem. Your copy replaces the theme's whole sprite, so start from the theme's file.
- **Page layouts.** A layout of your own can render one of the theme's pages through its partial under `layouts/_partials/unity/page/`, and the page still loads that partial's script. For example, `layouts/portfolio.html` holding `{{ define "main" }}{{ partial "unity/page/projects.html" . }}{{ end }}` renders the projects grid on every page with `layout = "portfolio"`. The keyboard shortcuts dialog finds the projects grid and the solitaire table only by the theme's `layout` names. It leaves out their keys on a site that renders them only under layouts of its own.
- **Anything else.** Copy a file from the theme's `layouts/` into your site's `layouts/` at the same path and edit it. The theme keeps its partials under `layouts/_partials/unity/`, so your site's own partials, such as `_partials/head.html` or `_partials/author.html`, never replace them. To override one, copy it to `layouts/_partials/unity/<path>` in your site. The `extend-*` hooks stay at the top of `layouts/_partials/`, because they are yours to add. The theme keeps its own assets under `assets/unity/`, so your site's `assets/css/`, `assets/js/`, and `assets/icons/` never replace them, and a copy under `assets/unity/` overrides the theme's file at that path. Keep the theme's `data-*` attributes and `up-` classes in your copy, because scripts find elements such as the panel's battery and volume glyphs by them.

## Example site

```bash
cd themes/unity
hugo server -s exampleSite --themesDir ../..
```

The example site uses every layout, shortcode, and render hook, so `hugo --printUnusedTemplates` against it reports nothing.

## Development

```bash
npm install
npm run typecheck        # production sources
npm run typecheck:test   # test sources
npm run typecheck:node   # dev scripts and Vitest config
npm run lint             # biome lint over the scripts and tooling
npm test                 # vitest: the scripts, the stylesheet, and the i18n keys
npm run test:watch       # vitest, rerun on each change
npm run test:sites       # hugo: the example site and small test sites, warnings fatal
npm run test:browser     # playwright: every example page in Chromium
```

The dev tooling needs Node 22.18 or later on the 22 line, or Node 24.2 or later. Both releases run the TypeScript under `scripts/` without a flag.

The browser suite serves the example site with the Content Security Policy under [Customizing](#customizing). It fails on any uncaught exception or console error that a page raises while it loads and starts the desktop. It also fails on each inline script or style that the policy blocks. It runs Chromium through Playwright, so download the browser once with `npx playwright install chromium`.

The theme vendors xterm.js and pdf.js under `assets/unity/third_party/`, so sites build without npm. To upgrade either, edit the version in `scripts/vendor-xterm.ts` or `scripts/vendor-pdfjs.ts` and run `npm run vendor:xterm` or `npm run vendor:pdfjs`.

The Ubuntu Mono symbols faces under `assets/unity/fonts/` are subsets of Iosevka Fixed. To upgrade Iosevka, edit the version in `scripts/vendor-iosevka.py`, run `npm run vendor:iosevka`, and change the version under [License](#license) to match. The script runs through [uv](https://docs.astral.sh/uv/), which installs the Python packages that the script pins.

The `js_` keys in `i18n/en.toml` hold the strings that the scripts show, and `assets/unity/js/i18n-keys.ts` types them for tsc. After adding, renaming, or removing a `js_` key or a placeholder, run `npm run i18n:types` to regenerate that file.

The bash-conformance suite skips itself where bash is absent. The suite that checks Hugo's output against the scripts' types builds the example site and a bare site. It skips itself where Hugo is absent.

## License

Apache-2.0. See [LICENSE.md](https://github.com/MacroPower/macropower.github.io/blob/main/themes/unity/LICENSE.md).

- [Ubuntu font family](https://design.ubuntu.com/font) 0.83 ([Ubuntu Font Licence 1.0](https://ubuntu.com/legal/font-licence)), self-hosted subsets under `assets/unity/fonts/`. The licence text is in `LICENCE.txt` and Canonical's copyright notice is in `copyright.txt` in the same directory.
- [Iosevka](https://typeof.net/Iosevka/) 34.9.2 ([SIL Open Font License 1.1](https://openfontlicense.org/)), subsets of Iosevka Fixed under `assets/unity/fonts/` that draw Ubuntu Mono's arrows, box drawing, block elements, and geometric shapes. The license text and copyright notice are in `iosevka-LICENSE.md` in the same directory.
- [xterm.js](https://xtermjs.org/) 6.0.0 (MIT), vendored under `assets/unity/third_party/xterm/`.
- [pdf.js](https://mozilla.github.io/pdf.js/) 6.5.438 legacy build (Apache-2.0), vendored under `assets/unity/third_party/pdf-js/`.
- Ubuntu and Unity are trademarks of Canonical Ltd. This theme is a fan recreation, and Canonical neither endorses it nor has any affiliation with it.
