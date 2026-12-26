# Studio

These rules cover the MIDI player in `daw.ts`, `audio.ts`, and `_partials/unity/daw-window.html`.

- `_partials/unity/playlist.html` resolves the Studio's MIDI files from the site. An empty playlist removes every Studio surface, so gate any new one on it.
- `baseof.html` builds the app bundle with the esbuild define `UP_STUDIO` set to whether the playlist has tracks, and publishes the Studio's variant as `js/app-studio.js`. esbuild then drops the Studio's code from a site without MIDI files. Every call into `daw.ts` or `audio.ts` from another module goes inside an `if (UP_STUDIO)` block or after `UP_STUDIO &&`. Never guard one with an early `if (!UP_STUDIO) return`, because esbuild keeps the modules that the code after a return names. esbuild also keeps a module's top-level calls and object spreads even when nothing reads their results. Keep both off the top level of `daw.ts` and `audio.ts`. Build a table that calls `t()` inside the function that reads it, as `initDaw()` does. The `bare` site in `scripts/build-sites.ts` fails when `js/app.js` carries the Studio's code or its label keys.
