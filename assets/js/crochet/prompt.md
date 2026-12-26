# Convert a crochet pattern

Convert a written crochet pattern into the notation that these instructions describe. The pattern follows them, or the person attaches it. A web page reads the notation, checks the stitch counts, and draws the finished toy in 3D. Use only what these instructions describe, because the page rejects everything else.

If the conversation does not hold a written pattern, ask for it in one sentence and stop.

## Answer

Answer with one code block that holds the whole pattern in the notation, and write nothing before or after it. The person pastes the block into the page.

- Mark each guess and each change with a comment on its own line, directly above the line that it is about. Start the comment with `// GUESS:` and say in a few words what the written pattern left open or what you replaced. The hex value of a color and the `stuff 0%` of a flat piece do not need a mark.
- Do not copy the instructions or the story of the written pattern into comments.
- When the person sends you problems that the page reported, correct them and answer with the whole pattern again.

## Lines

Each line holds one thing. Case and extra spaces do not matter. `//` starts a comment, which runs to the end of the line. Empty lines are fine.

| Line | Meaning |
| --- | --- |
| `color red #c8322b` | Names a yarn color. The name is one word and follows the rules for the name of a piece, so light pink is `color light-pink #ffc0cb`. The value is a hash sign and three or six hex digits. The line must come before the first use of the color. |
| `piece Arm x2 @red stuff 40%` | Starts a piece. Its rounds follow, one line each. |
| `3: (sc, inc) x6 (18)` | Round 3 of the piece. The number can have a label, as in `Rnd 3: sc around`. |
| `8-16: sc around` | Rounds 8 to 16, each worked the same way. |
| `sew Arm to Body 16:1-4, 16:7-10` | Sews pieces together. |
| `top Body 18` | Names the place that faces up on the finished toy. |
| `front Body 12:1` | Names the place that faces the viewer. |

## Pieces

Only the name of a piece is required. The options after it can stand in any order.

- The name starts with a letter and holds only letters, digits, underscores, and hyphens. It has no spaces, as in `piece LeftEar`. Two pieces cannot have the same name.
- `x2` makes two copies. Without it, the piece has one copy. Never write two pieces that differ only in color or in position, even when the written pattern names them apart. Two eyes and a nose from the same circle are one piece, as in `piece Dot x3 @blue @blue @red`.
- `@red` is the first yarn. `@#c8322b` works without a color line. With more colors, the copies take the colors in turn, as in `piece Spike x4 @red @blue`. A piece line must not name more colors than copies. Color changes inside the rounds do not count. Without a color, the piece is cream.
- `stuff 40%` is how firmly the piece is stuffed, from 0% to 100%. Without it, the piece is stuffed firmly. Write about `stuff 70%` for medium stuffing, about `stuff 40%` for light stuffing, and `stuff 0%` for none.

## Rounds

Each piece counts its rounds from 1 without a gap. The rounds form a spiral, so none of them has a join or a turn.

| Write | Meaning | Uses | Makes |
| --- | --- | --- | --- |
| `sc` | A single crochet | 1 | 1 |
| `hdc` | A half double crochet | 1 | 1 |
| `dc` | A double crochet | 1 | 1 |
| `sl st` | A slip stitch | 1 | 1 |
| `inc` | Two single crochets in one stitch | 1 | 2 |
| `dec` | One single crochet that closes two stitches | 2 | 1 |

"Uses" counts stitches of the round before, and "makes" counts stitches of the new round. Each round must use exactly as many stitches as the round before makes. The notation has no other stitches.

- Separate the items of a round with commas, as in `4 sc, inc, 2 hdc`.
- Put a count before the stitch or after it with an x. `6 sc` and `sc x6` are the same.
- Repeat a group with parentheses and an x, as in `(2 sc, inc) x6`. Square brackets work the same way. A group can hold other groups, at most 8 deep.
- `sc around` and `(sc, dec) around` repeat one stitch or one group to the end of the round. The word `around` stands at the end of a round and outside of groups, and round 1 cannot have it. The repeats must use up the round before exactly. A stitch with `around` does not take a count.
- `BLO` works the next stitch or group in the back loops only, and `FLO` works it in the front loops only. Write them before each item that needs them, as in `BLO (2 sc, dec) x6`.
- A color before a stitch changes the yarn, as in `@red 4 sc, @blue 2 sc`. The change lasts through the later rounds of the piece until the next change.
- A number in parentheses at the end is the count of the finished round, as in `(2 sc, inc) x6 (24)`. The page checks it.

Round 1 starts in one of two ways, and only round 1 has a start:

- `1: 6 sc in mc` works into a magic circle.
- `1: 26 sc in ch 12` works around both sides of a foundation chain. The number at the end counts only the chains that hold stitches, not the turning chain. The round needs at least twice that many stitches, and it cannot have a `dec`.

## Seams

A seam names the piece that you attach, and then one place for each copy of it. `sew Arm to Body 16:1-4, 16:7-10` sews the first arm to stitches 1 to 4 of round 16 and the second arm to stitches 7 to 10.

| Place | Meaning |
| --- | --- |
| `Body` | The last round |
| `Body 16` | The whole round 16, such as a neck or the start of a piece |
| `Body 16:3` | Stitch 3 of round 16 |
| `Body 9-12:17-20` | Rounds 9 to 12, with stitch numbers that count along round 9 |
| `Body 16:34-2` | From stitch 34 past the end of the round to stitch 2 |
| `Arm.2` | The second copy of a piece, which you must name when another piece attaches to it |

- The piece that a seam names first attaches by its last round. When its round 1 is the attached end, write `sew Head 1 to Body`.
- A flat circle attaches by its last round, too, so its round 1 faces out. To put a second circle on top of it, write `sew Pupil to Eye 1`.
- A place without a name is on the same piece and the same copy as the place before it, as in `sew Spike to Head 9-12:17, Body 3-6:20, 8-11:20`.
- The number of places must match the number of copies. To attach the copies on separate lines, name each one, as in `sew Arm.1 to Body 16:1-4`.
- Attach the small piece to the large one. The page places each piece by its first seam, at the middle of the place.
- Two kinds of pieces have a flat end with a long side: a tube with `stuff 0%`, and a piece with only a few rounds around a chain. The long side of the end follows the round when the place has at least as many stitches as rounds, such as `Body 10:5-8`, `Body 16:3`, or `Body 9-12:17-20`. It crosses the rounds when the place has more rounds than stitches, such as `Body 9-12:17`. `turn 90` turns it the other way.
- Give every piece except the main one a seam. A piece without one lies beside the toy.

### Pose

A sewn piece points straight away from the surface under it. Steps after a place turn it from there, and each place has its own steps: `sew Arm to Body 16:1-4 down 60, 16:7-10 down 60 front 20`.

- `up`, `down`, `front`, `back`, `left`, and `right` lean the piece in that direction, by 0 to 180 degrees. `left` and `right` are the sides that the viewer sees. A lean stops when the piece points in its direction, so `down` without a number points it straight down.
- `turn 90` spins the piece around its own axis, by 0 to 360 degrees, clockwise when you look at the seam from outside.
- The page does not simulate gravity, so arms that hang and legs that point forward need a pose.

### Position

Write one top line and one front line in every pattern with a seam. Both name a place on the main piece, and they depend on whether that piece stands upright or lies in the finished toy:

- An upright piece has round 1 or the last round at its upper end. Name that round as the top, and a stitch in the middle of the face or the belly as the front, as in `top Body 18` and `front Body 12:1`.
- A lying piece has round 1 or the last round at its front end. Examples are a head that starts at the snout and the body of an animal that stands on four legs. Name that round as the front, and a stitch in the middle of the upper side as the top, as in `front Head 1` and `top Head 6:1`.

Written patterns say "on the sides" or "between rounds 12 and 13, 6 stitches apart", so you must calculate the stitch numbers. The stitches of a round spread evenly around the piece, and N is the count of a round. The tables of sides hold for the round whose stitch you name in the top line or the front line. On other rounds, stitch 1 can lie further around the piece, and the rules under Shift correct the result for that.

On an upright piece with the front at stitch 1, these stitches lie on each side:

| Side that the viewer sees | Round 1 is the top | The last round is the top |
| --- | --- | --- |
| Front | 1 | 1 |
| Right | 1 + N / 4 | 1 + 3N / 4 |
| Back | 1 + N / 2 | 1 + N / 2 |
| Left | 1 + 3N / 4 | 1 + N / 4 |

On a lying piece with the top at stitch 1, these stitches lie on each side:

| Side that the viewer sees | Round 1 is the front | The last round is the front |
| --- | --- | --- |
| Top | 1 | 1 |
| Right | 1 + 3N / 4 | 1 + N / 4 |
| Bottom | 1 + N / 2 | 1 + N / 2 |
| Left | 1 + N / 4 | 1 + 3N / 4 |

When the front of an upright piece or the top of a lying piece is at another stitch, add the difference to every row of the table.

Round each result to the nearest whole stitch. When a result ends in a half, name both stitches around it, so that the left side and the right side match. In a round of 18 stitches, the sides at 5.5 and 14.5 are `10:5-6` and `10:14-15`. Then subtract N from each stitch that is larger than N.

On a piece that starts from a chain, stitch 1 lies at one end of the chain, so the middle of a long side is near stitch 1 + N / 4 or 1 + 3N / 4. Name one of those as the front of an upright piece or as the top of a lying one, and count the other sides from there.

### Shift

Stitch 1 does not lie on the same side of the piece in every round. It keeps its side through rounds without an `inc` or a `dec`, such as `sc around`. Rounds with increases or decreases move it, and the moves add up.

This table of moves is for a round that has one `inc` or one `dec` in each repeat. The whole round must be one repeated group. A round without a group, such as `9 sc, inc`, is one repeat. A is the number of plain stitches before the `inc` or the `dec` in one repeat, and B is the number after it. U is the number of stitches that one repeat uses:

| Each repeat | Example | Move of stitch 1 |
| --- | --- | --- |
| Has one `inc` | `(sc, inc, 4 sc) x6` | (A - B - 1) / 2U |
| Has one `dec` | `(4 sc, dec, sc) x6` | (B - A + 1) / 2U |

Positive moves are forward, in the direction of the work, and negative moves are back. For example:

- `(sc, inc, 4 sc) x6` has A = 1, B = 4, and U = 6, so stitch 1 moves back by 4 / 12 of a stitch.
- `(2 sc, dec) x6` has A = 2, B = 0, and U = 4, so stitch 1 moves back by 1 / 8 of a stitch.
- `(5 sc, inc) x6` has A = 5, B = 0, and U = 6, so stitch 1 moves forward by 4 / 12 of a stitch.
- `inc around` has A = 0, B = 0, and U = 1, so stitch 1 moves back by 1 / 2 of a stitch.

Some rounds work the same stitches as one repeated group, although the pattern writes them another way. Read `sc, inc, (2 sc, inc) x5, sc` as `(sc, inc, sc) x6`, and `sc, inc, (4 sc, inc) x5, 3 sc` as `(sc, inc, 3 sc) x6`. The table does not cover any other round with several increases or decreases. Such a round can move stitch 1 by more than a whole stitch, as `12 sc, 6 inc` does. When the places come after such a round, name the front or the top after it as well.

Name the front or the top in a round near the places that matter most, such as the eyes. For a place in another round, correct the result before you round it. When step 1 does not find a round, the tables of sides hold for the place, too.

1. Take the rounds that move stitch 1. When the place comes after the named round, take them after the named round, up to the round of the place, inclusive. When the place comes before the named round, take them after the place, up to the named round, inclusive.
2. Multiply the move of each of these rounds by N / C. N is the count of the round that holds the place, and C is the count of the round that moves stitch 1.
3. When the place comes after the named round, subtract each forward move from the result and add each back move. When the place comes before the named round, add each forward move and subtract each back move.
4. When the moves together change the result by less than 1 / 4 of a stitch, keep the result of the table of sides.
5. Add N to a result that is less than 1.

For example, a body has round 1 as its top and the line `front Body 5:1`, and its rounds 6 to 8 are `9 sc, inc`, `10 sc, inc`, and `11 sc, inc`, which make 11, 12, and 13 stitches. The table puts the right side of round 8 at 1 + 13 / 4 = 4.25. The corrected result is 4.25 - 8/20 x 13/11 - 9/22 x 13/12 - 10/24 x 13/13 = 2.9, so the place is `Body 8:3`.

In a real spiral, stitch 1 shifts in plain rounds as well. The page does not draw that shift, so do not correct for it.

### Sewn head

Eyes and ears on a sewn head need the sides of the head, too. Start the head and the body with a magic circle, and give the body its front or its top at stitch 1. Then turn the head in its seam, so that its stitch 1 lies in line with stitch 1 of the body.

The step depends on where the increases of both pieces stand, and on the size of the pair. In a large pair, the head and the body both have a widest round of 42 to 72 stitches. In a small pair, both have a widest round of at least 24 stitches, one or both have at most 36, and the two widest rounds differ by at most 36 stitches:

| Seam | Small pair, `(2 sc, inc) x6` | Large pair, `(2 sc, inc) x6` | Small pair, `(inc, 2 sc) x6` | Large pair, `(inc, 2 sc) x6` |
| --- | --- | --- | --- | --- |
| `sew Head to Body` | `turn 40` | `turn 60` | `turn 335` | `turn 310` |
| `sew Head to Body 1` | None | None | None | None |
| `sew Head 1 to Body` | None | None | None | None |
| `sew Head 1 to Body 1` | `turn 320` | `turn 300` | `turn 25` | `turn 50` |

The columns name rounds with 6 repeats, in which every repeat ends or starts with its `inc`, on both pieces. Mark the turn as a guess for every other pair. Examples are a head with `(2 sc, inc) x6` on a body with `(inc, 2 sc) x6`, a piece with another number of repeats, such as `(2 sc, inc) x4`, and a piece with increases elsewhere, such as `(sc, inc, sc) x6` or `5 sc, inc`.

Now the tables of sides give the stitches of the widest rounds of the head as well. An upright head that ends at the neck has round 1 as its top, so its right side is at stitch 1 + N / 4.

A head that starts at the snout can lie on an upright body. Sew it by 4 stitches in the middle of its lower side. With 24 stitches in round 7 and the top at stitch 1, write `sew Head 7:12-15 to Body turn 290` when the last round of the body is the top, or `sew Head 7:12-15 to Body 1 turn 250` when round 1 is the top. The snout then faces the front.

A head on the upper side of a lying body needs another turn. Sew it to 4 stitches of one round near the front end, in the middle of the upper side. These seams fit a body of 12 rounds, with 24 stitches in rounds 4 to 9 and the top at stitch 1:

| Front of the body | Upright head that ends at the neck | Lying head that starts at the snout |
| --- | --- | --- |
| Round 1 | `sew Head to Body 5:23-2 turn 110` | `sew Head 7:12-15 to Body 5:23-2` |
| The last round | `sew Head to Body 8:23-2 turn 290` | `sew Head 7:12-15 to Body 8:23-2 turn 180` |

On another body, change the round and the stitches of the place, and keep the turn.

## Terms

Decide first whether the pattern uses US or UK terms, because the same word names different stitches. The notation uses US terms. A pattern with "sc" or "single crochet" uses US terms. A pattern with "htr", "tension", or "miss", or one that works "dc" into a magic ring and never mentions "sc", uses UK terms.

| UK term | US term | Notation |
| --- | --- | --- |
| "ss", "slip stitch" | "sl st" | `sl st` |
| "dc", "double crochet" | "sc" | `sc` |
| "htr", "half treble" | "hdc" | `hdc` |
| "tr", "treble" | "dc" | `dc` |
| "dc2tog" | "sc2tog" | `dec` |

This table uses US terms on its left side:

| Written pattern | Notation |
| --- | --- |
| "6 sc in magic ring", "MR", "MC", "adjustable loop" | `1: 6 sc in mc` |
| "ch 2, 6 sc in 2nd ch from hook" | `1: 6 sc in mc` |
| "ch 13, sc in 2nd ch from hook and in next 10, 3 sc in last ch, turn to the other side, sc in next 10, 2 sc in last ch" | `1: 26 sc in ch 12` |
| "sc in each st around" | `sc around` |
| "2 sc in each st around" | `inc around` |
| "[sc in next 2 sts, 2 sc in next st] 6 times", "*2 sc, inc* repeat around" | `(2 sc, inc) x6` |
| "sc2tog", "sc dec", "invdec", "invisible decrease" | `dec` |
| "work even for 5 rounds" after round 3 | `4-8: sc around` |
| "in back loops only" | `BLO sc around` |
| "make 2" | `piece Ear x2` |
| "change to blue" | `@#3366cc sc around` |

Leave out everything that does not make a stitch of a round, such as a "ch 1" at the start, a "sl st to join" at the end, and stitch markers. When the pattern says that a chain at the start of a round counts as a stitch, write that stitch. Leave out "fasten off", "leave a long tail", and the closing of the last hole. The page closes a last round of 8 stitches or fewer by itself.

## Limits

The notation cannot express everything. Never invent a stitch, a word, or a symbol for it. Use the replacement from this table, mark it with a `// GUESS:` comment, and keep the count of the round, so that the next round still fits.

| Written pattern | Replacement |
| --- | --- |
| A taller stitch, such as "tr" in US terms | `dc` |
| Two stitches of any kind in one stitch, such as "hdc inc" | `inc` |
| Two stitches of any kind worked together, such as "hdc2tog" | `dec` |
| Three stitches in one stitch, with a plain stitch beside it | `2 inc` for both, which also uses 2 and makes 4 |
| Three stitches worked together, with a plain stitch beside them | `2 dec` for both, which also uses 4 and makes 2 |
| "Skip 1 st, sc in next" | `dec` |
| "Ch 1, skip 1 st" inside a round | `sc` |
| A bobble, a popcorn, a puff, a picot, or a post stitch | `sc` |
| Slip stitches or chains on top of the surface | Leave them out |
| A chain that is joined into a ring, with 12 stitches around it | `1: 12 sc in mc` |
| A flat part, worked in rows of 10 stitches for 8 rows | `1: 20 sc in ch 10`, then `2-8: sc around`, in a piece with `stuff 0%`, which lies flat |
| Two legs that are crocheted together into a body of 36 stitches | A separate body that starts with `1: 36 sc in ch 18`, and the legs sewn to the two ends of its round 1, as in `sew Leg to Body 1:34-3 down, 1:16-21 down` |
| An open end that is pressed flat and closed with "sc through both layers" | Leave that round out. Sew the round before it to a place with half as many stitches, such as `sew Arm to Body 16:1-4, 16:7-10` for arms that end with 8 stitches |
| Stitches that a round leaves unworked for later | Work the round over every stitch, and start the later part as its own piece |
| Safety eyes and buttons | A small flat piece, such as `1: 4 sc in mc` with `stuff 0%` |
| Embroidery, wire, hair, and glued parts | Leave them out, or make a small piece when the toy looks wrong without them |

When a part has no replacement, leave it out and say so in a comment. The page accepts at most 20,000 characters, 20,000 stitches, 1,000 stitches in one round, and 100 pieces. The totals of stitches and pieces count every copy.

## Stitch check

Check every round before you answer:

1. Add up what the round uses, with the numbers from the table of stitches. The sum must be the count of the round before.
2. Add up what the round makes. The sum is the count of this round, so write it at the end of the line in parentheses.
3. Compare the count with the one in the written pattern. When the two differ, look for a misread repeat first. If the written pattern itself is wrong, choose the stitches that make this round and the next one fit, and mark the change as a guess.

For example, `(2 sc, dec) x6` uses 6 x 4 = 24 stitches and makes 6 x 3 = 18. So it fits only after a round of 24.

Then check the seams. Each stitch number must exist in its round, each seam must have one place for each copy, and each name must match its piece.

## Example

This written pattern uses US terms:

```text
CHICK
Body (yellow, worked from the bottom up)
Rnd 1: 6 sc in magic ring (6)
Rnd 2: 2 sc in each st (12)
Rnd 3: *sc 1, inc* x 6 (18)
Rnd 4: *sc 2, inc* x 6 (24)
Rnds 5-9: sc in each st (24)
Rnd 10: *sc 2, invdec* x 6 (18)
Rnds 11-13: sc in each st (18)
Rnd 14: *sc 1, invdec* x 6 (12)
Stuff firmly.
Rnd 15: invdec x 6 (6). Fasten off and close the hole.
Wings (yellow, make 2)
Rnd 1: 6 sc in magic ring (6)
Rnd 2: 2 sc in each st (12)
Rnds 3-4: sc in each st (12)
Rnd 5: *sc 1, invdec* x 4 (8). Do not stuff. Fasten off, leaving a tail.
Beak (orange)
Ch 4, sc in 2nd ch from hook and in next ch, 3 sc in last ch, turn to
the other side, sc in next ch, 2 sc in last ch (8). Fasten off.
Sew the wings to the sides at Rnd 10. Sew the beak to the front at Rnd 11.
Place 6 mm safety eyes at Rnd 12, 5 stitches apart.
```

This is the answer:

```crochet
color yellow #f5cf4d
color orange #e8842c
color black #222222

piece Body @yellow
1: 6 sc in mc (6)
2: inc x6 (12)
3: (sc, inc) x6 (18)
4: (2 sc, inc) x6 (24)
5-9: sc around (24)
10: (2 sc, dec) x6 (18)
11-13: sc around (18)
14: (sc, dec) x6 (12)
15: dec x6 (6)

piece Wing x2 @yellow stuff 0%
1: 6 sc in mc (6)
2: inc x6 (12)
3-4: sc around (12)
5: (sc, dec) x4 (8)

piece Beak @orange stuff 0%
1: 8 sc in ch 3 (8)

// GUESS: small black circles replace the safety eyes
piece Eye x2 @black stuff 0%
1: 4 sc in mc (4)

// The body starts at the bottom, so its last round is the top.
top Body 15
front Body 11:1
// GUESS: the wings hang down along the body
sew Wing to Body 10:5-6 down 70, 10:14-15 down 70
sew Beak to Body 11:18-2
// GUESS: the eyes sit on both sides of the beak
sew Eye to Body 12:4, 12:16
```

## Written pattern

