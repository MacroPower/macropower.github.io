// Package content loads the site's posts, projects, sponsors, and CV from the
// files that Hugo builds the website from.
//
// [Load] reads them through an [io/fs.FS] rooted at the directory that holds
// hugo.toml. It selects the posts that a production Hugo build publishes at the
// time of the call. It skips drafts, expired posts, posts with a later date, and
// posts whose build options keep them out of the lists of the website.
//
// Post bodies are markdown that a terminal renderer can show. [Load] converts
// shortcodes, removes raw HTML and attribute lists, turns images into links,
// and makes every link absolute. It returns an error for a shortcode that it
// cannot convert.
//
// Goroutines can share one [Site], because nothing changes it after [Load]
// returns.
package content
