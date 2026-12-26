+++
title = "Crochet"
layout = "crochet"
date = "2026-12-26"
description = "Write a crochet pattern in a short notation, see the toy in 3D, check its stitch counts, and share it with a link."
+++

## Notation

Each line of a pattern is a color, a piece, a round, a seam, or a side of the toy. Capital letters and extra spaces do not matter, and `//` starts a comment.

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
- `sew Pupil to Eye 1` puts a pupil on the front of a flat eye, because you sew the last round of the eye to the head.
- The long side of a flat end lies along the long side of its place. `Head 12-15:17` therefore sews a flat spike across the rounds, and `Head 12:15-18` sews it along round 12.

### Pose

A sewn piece points straight away from the surface under it. Steps after a place turn the piece from there.

`sew Arm to Body 16:1-4 down 60, 16:7-10 down 60` leans both arms 60 degrees toward the ground.

- A lean takes `up`, `down`, `front`, `back`, `left`, or `right`. Left and right are the sides that you see from the front.
- A lean stops when the piece points in its direction. `down` without a number always points the piece straight down.
- `turn 90` spins the piece around its own axis, clockwise when you look at the seam from outside.
- `down 60 front 20` takes one step after the other.

Two lines tell the page how the toy stands. Each one names a place, as a seam does.

- `top Body 18` makes round 18 of the body face up.
- `front Head 1` makes round 1 of the head face the front.

Without these lines, round 1 of the piece that holds the others faces up. With only a `front` line, the page keeps that round as high as it can. The leans of a pose do not change how the toy stands.

### Model

The page draws the whole toy in 3D when the pattern has a seam. Without one, it draws one piece at a time. The first menu beside **Model** picks the toy or one of its pieces, and the second menu picks the yarn.

- Worsted is a smooth yarn with twisted strands.
- Chenille is a thick, fuzzy yarn, like the plush yarn of many toys. Its fibers hide part of the stitches. A model of about 4,000 stitches or more shows the thick strands without the fibers.

A thicker yarn does not change the proportions of the model. You can change the view in these ways:

- Drag the model to turn it, or select it and press the arrow keys. On a phone, drag sideways, because a drag up or down scrolls the page.
- The plus and minus buttons zoom, and so do the `+` and `-` keys and a pinch. The scroll wheel zooms after you click the model.
- The button beside them returns to the first view, and so does the `0` key.

The model follows the stitch counts, so the same pattern always gives the same model. In the model of a single piece, round 1 is at the top. Each round is a ring that is as long as its stitches. Stuffing rounds a piece out. A tube without stuffing lies flat, and a closed pouch without stuffing sinks. When a piece narrows to 8 stitches or fewer in its last round, the model draws that round closed, as the yarn tail does.

The model spreads the stitches of a round evenly. Increases on one side of a round widen the whole round, so the model does not show the bump that they make in the real piece.

The page joins the pieces at the middle of each place:

- The first seam that joins a piece to the toy places it. The page checks the other seams of the piece but does not use them in the model.
- A pose turns the first piece of its seam. When another seam already places that piece, the pose turns the second piece.
- The model does not simulate gravity, so a limb hangs only when its pose says so. A pose can also push one piece through another.
- Pieces without a seam lie beside the toy.

### Links

The page keeps the pattern and the yarn in its address, after the `#`. The browser does not send that part to a server. **Copy link** copies the whole address.
