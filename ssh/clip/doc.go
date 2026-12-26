// Package clip stores short videos for terminals and plays them. Every cell of
// the terminal shows two pixels, one in each color of the character "▀".
//
// A [Clip] holds the cells that change from one frame to the next, so playing
// it needs little CPU time and no video decoder. [New] makes a clip from
// images, [Write] and [Read] store clips, and a [Player] draws one.
package clip
