+++
title = "Crochet"
layout = "crochet"
date = "2026-12-26"
description = "Write a crochet pattern in a short notation, see each piece in 3D, check its stitch counts, and share it with a link."
+++

## Notation

Each line of a pattern is a color, a piece, a round, or a seam. Capital letters and extra spaces do not matter, and `//` starts a comment.

### Colors

`color red #c8322b` names a yarn. `@red` uses it, and `@#c8322b` uses a color without a name.

### Pieces

`piece Arm x2 @red stuff 40%` starts a piece, and the rounds of the piece follow on their own lines. Only the name is required.

- `x2` makes two copies.
- `@red` is the first yarn of the piece. With more colors, such as `piece Spike x4 @red @blue`, the copies take the colors in turn.
- `stuff 40%` is how firmly you stuff the piece, from 0% to 100%. A piece without it is stuffed firmly.

### Rounds

`3: (sc, inc) x6` is round 3. `8-16: sc around` works rounds 8 to 16 the same way.

| Write | Meaning |
| --- | --- |
| `sc`, `hdc`, `dc`, `sl st` | One stitch: single, half double, or double crochet, or a slip stitch |
| `inc` | Two single crochets in one stitch |
| `dec` | One single crochet that closes two stitches |
| `6 sc` or `sc x6` | Six stitches |
| `(2 sc, inc) x6` | A group, worked six times |
| `sc around`, `(sc, dec) around` | A stitch or a group, repeated to the end of the round |
| `BLO sc`, `FLO (sc, inc) x6` | Back loops only or front loops only, for the next stitch or group |
| `@red 4 sc, @blue 2 sc` | A change of yarn, which lasts until the next change |
| `(18)` at the end | The number of stitches in the finished round, which the page checks |

Round 1 starts in one of two ways:

- `1: 6 sc in mc` works into a magic circle.
- `1: 26 sc in ch 12` works around both sides of a chain. The number after `ch` counts only the chains that you work into, not a turning chain.

### Seams

`sew Arm to Body 16:1-4, 16:7-10` sews the last round of each arm to round 16 of the body. The first arm covers stitches 1 to 4, and the second arm covers stitches 7 to 10.

- A piece with copies needs one place for each copy. The places can be on different pieces, such as `sew Spike to Head 9-12:17, Body 3-6:20`.
- A place without a name is on the same piece, and the same copy, as the place before it.
- `Body 9-12:17-20` covers rounds 9 to 12. The stitch numbers count along the first of those rounds.
- `Body 16:34-2` passes the end of the round. It covers the stitches from 34 to the last one, then stitches 1 and 2.
- `Body 16` is the whole round, and `Body` alone is the last round.
- `Arm.2` is the second copy of a piece.
- `sew Head 1 to Body` sews round 1 of the head instead of its last round.

### Model

The page draws one piece of the pattern in 3D. The first menu beside **Model** picks the piece, and the second menu picks the yarn.

- Worsted is a smooth yarn with twisted strands.
- Chenille is a thick, fuzzy yarn, like the plush yarn of many toys. Its fibers hide part of the stitches. A piece of about 4,000 stitches or more shows the thick strands without the fibers.

A thicker yarn does not change the proportions of the piece. You can change the view in these ways:

- Drag the model to turn it, or select it and press the arrow keys. On a phone, drag sideways, because a drag up or down scrolls the page.
- The plus and minus buttons zoom, and so do the `+` and `-` keys and a pinch. The scroll wheel zooms after you click the model.
- The button beside them returns to the first view, and so does the `0` key.

The model follows the stitch counts, so the same pattern always gives the same model. Round 1 is at the top, and each round is a ring that is as long as its stitches. Stuffing rounds a piece out. A tube without stuffing lies flat, and a closed pouch without stuffing sinks. When a piece narrows to 8 stitches or fewer in its last round, the model draws that round closed, as the yarn tail does.

The model spreads the stitches of a round evenly. Increases on one side of a round widen the whole round, so the model does not show the bump that they make in the real piece.

### Links

The page keeps the pattern and the yarn in its address, after the `#`. The browser does not send that part to a server. **Copy link** copies the whole address.
