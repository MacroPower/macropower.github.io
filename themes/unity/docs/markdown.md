# Markdown and feeds

These rules cover the render hooks, the shortcodes, images, and `rss.xml`.

- The render hooks under `_markup/` own Markdown output. A hook whose markup a feed reader cannot use has a `.rss.xml` twin, and the link and image hooks share their resolution with their twins through `_partials/unity/markup/`. Change a hook and its twin together.
- Take an image's width, height, and copies from the image that `_partials/unity/upright-image.html` returns. Browsers turn a phone photo upright by its Exif orientation, but Hugo's copies drop the tag, so a copy of the original comes out sideways. The `images` and `share` sites in `scripts/build-sites.ts` check a turned image in a post and in the share tags.
- `_shortcodes/youtube.html` replaces Hugo's embedded youtube shortcode, because Hugo's sizes the player with style attributes. It copies Hugo's template with the changes its header lists. Keep its arguments and `privacy.youtube` handling the same as Hugo's, and diff the two when Hugo changes its copy. The `youtube` site in `scripts/build-sites.ts` checks it.
- `_shortcodes/spotify.html` and `_shortcodes/youtube.html` each have a `.rss.xml` twin that renders a link to the media, because a feed reader shows a player without the theme's stylesheet. The spotify shortcode and its twin read their arguments through `_partials/unity/markup/spotify.html`. The youtube twin repeats the argument handling it needs from `youtube.html`, because `youtube.html` stays a copy of Hugo's. Change a shortcode and its twin together. The `feed` and `youtube` sites in `scripts/build-sites.ts` check the twins.
- `rss.xml` renders every feed. The home feed lists only the blog's posts, so utility pages never surface as entries.
