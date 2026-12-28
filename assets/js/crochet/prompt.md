# Convert a crochet pattern

Convert a written crochet pattern into the notation that these instructions describe. The pattern follows them, or the person attaches it. A web page reads the notation, checks the stitch counts, and draws the finished object in 3D, such as a toy, a mug, or a hat. Use only what these instructions describe, because the page rejects everything else.

If the conversation does not hold a written pattern, ask for it in one sentence and stop.

## Answer

Answer with one code block that holds the whole pattern in the notation, and write nothing before or after it. The person pastes the block into the page.

- Mark each guess and each change with a comment on its own line, directly above the line that it is about. Start the comment with `// GUESS:` and say in a few words what the written pattern left open or what you replaced. The hex value of a color, the `stuff 0%` of a flat piece, and the missing stuffing option of a hollow object do not need a mark.
- Do not copy the instructions or the story of the written pattern into comments.
- When the person sends you problems that the page reported, correct them and answer with the whole pattern again.

## Lines

Each line holds one thing. Case and extra spaces do not matter. `//` starts a comment, which runs to the end of the line. The page ignores empty lines and the fence lines of a Markdown code block.

| Line | Meaning |
| --- | --- |
| `color red #c8322b` | Names a yarn color. The name is one word and follows the rules for the name of a piece, so light pink is `color light-pink #ffc0cb`. The value is a hash sign and three or six hex digits. The line must come before the first use of the color. |
| `piece Arm x2 @red stuff 40%` | Starts a piece. Its rounds follow, one line each. |
| `3: (sc, inc) x6 (18)` | Round 3 of the piece. The number can have a label, as in `Rnd 3: sc around`. |
| `8-16: sc around` | Rounds 8 to 16, each worked the same way. |
| `sew Arm to Body 16:left, 16:right` | Sews pieces together. |
| `top Body 18` | Names the place that faces up on the finished object. |
| `front Body 12:1` | Names the place that faces the viewer. |

## Pieces

Only the name of a piece is required. The options after it can stand in any order.

- The name starts with a letter and holds only letters, digits, underscores, and hyphens. It has no spaces, as in `piece LeftEar`. Two pieces cannot have the same name.
- `x2` makes two copies. Without it, the piece has one copy. Never write two pieces that differ only in color or in position, even when the written pattern names them apart. Two eyes and a nose from the same circle are one piece, as in `piece Dot x3 @blue @blue @red`.
- `@red` is the first yarn. `@#c8322b` works without a color line. With more colors, the copies take the colors in turn, as in `piece Spike x4 @red @blue`. A piece line must not name more colors than copies. Color changes inside the rounds do not count. Without a color, the piece is cream.
- `stuff 40%` is how firmly the piece is stuffed, from 0% to 100%. Without it, the piece is stuffed firmly. Write about `stuff 70%` for medium stuffing, about `stuff 40%` for light stuffing, and `stuff 0%` for none.
- `stuff 0%` draws a tube flat, in two layers. Use it for a part that lies flat, such as a wing, an ear, or a strap. Never use it for a hollow object that holds its form, such as a mug and its handle, a basket, a hat, or a plant pot. Leave the option out there, as in `piece Mug @red`, even when the written pattern says not to stuff the object. The page then draws it round, with an open end and without anything inside.
- `panel` makes one flat layer that is worked in rows, as in `piece Wall x2 @red panel`. A panel cannot hold stuffing. The "Panels" section tells how to build a box.

## Rounds

Each piece counts its rounds from 1 without a gap. The rounds form a spiral, so none of them has a join or a turn. Only a panel has rows in place of rounds.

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
- `1: 26 sc in ch 12` works around both sides of a foundation chain. The number at the end counts only the chains that hold stitches, not the turning chain. The round needs at least twice that many stitches, and it cannot have a `dec`. Row 1 of a panel works along only one side.

## Panels

A panel is a flat piece that is worked in rows, such as a scarf, a window, or one side of a box. Its rounds are its rows, and `Wall 5` means row 5 of a panel.

- Row 1 works along one side of a chain and uses every chain that holds a stitch, as in `1: 12 sc in ch 12`. The number at the end does not count the turning chain.
- `sc across` means the same as `sc around`. Each row works back over the row before it, so write the stitches of every row in the order of work.
- A panel has two faces and four edges. In a wall with 8 rows that stands on its row 1, `Wall 1` is the lower edge and `Wall` is the upper edge. When that wall faces the front, `Wall 1-8:left` with all of its rows is the left edge, and `Wall 5:front` is on the outer face.
- A panel that is the main piece and hangs or stands, such as a scarf, needs its last row as the top and a middle row as the front, as in `top Wall` and `front Wall 5`.

### Box

Build a box, a house, or a vehicle with flat sides from panels, also when the written pattern stuffs it. Never replace a box with one piece that is worked in rounds, because the page draws that piece round.

1. The floor is the main piece. It lies with its row 1 at the front. Name a middle row as the top and row 1 as the front, as in `top Floor 5` and `front Floor 1`.
2. Stand each wall on an edge of the floor. Name row 1 of the wall, and write the pose `up`. On a floor with 10 rows, `sew End 1 to Floor 1 up, 10 up` adds the front wall and the back wall, and `sew Side 1 to Floor 1-10:left up, 1-10:right up` adds the left wall and the right wall.
3. Fold the lid from the upper edge of the front wall to the back, as in `sew Lid 1 to End.1 back`.

- One seam holds each panel. Leave out the seams between two walls, because the page only needs to know where each panel stands.
- The front wall and the back wall have as many stitches as the floor. In rows of `sc`, the left wall and the right wall have as many stitches as the floor has rows. Rows of `hdc` and `dc` are taller, so a side wall has about 1.4 stitches for each `hdc` row of the floor, or about 1.9 stitches for each `dc` row. All walls have the same number of rows, which is the height of the box. Keep the written counts when they are only a stitch or two off, because the page evens out such a difference when both edges have 8 stitches or more. When the written pattern works a wall sideways, swap its stitches and its rows.
- When the box is open at the bottom, such as a cover for a tissue box, the top is the main piece. Write the pose `down` after each place, as in `sew End 1 to Top 1 down, 10 down`.
- When the box has neither a floor nor a top, add a floor and mark it as a guess.
- A sloping roof leans from the upper edge of a wall, as in `sew Roof 1 to Side.1 right 45, Side.2 left 45`.
- To put a second box on the first one, lay its floor on the lid, as in `sew CabFloor to Lid 1-6:up`. Its row 1 is then at the front, too. Stand its own walls on that floor.

### Flat parts

A panel lies flat on another piece when its seam does not name a row, as in `sew Window to End.1 4-5:front`. Its row 1 is then at the bottom. On an upper side, its row 1 is at the front. `turn 90` after the place spins it.

- Each wall has the side of the object that it faces. A window in the front wall needs `front`, and a window in the left wall needs `left`, as in `sew Window to Side.1 4-5:left`.
- Wheels are circles in rounds, not panels. Sew them to the lower rows of the walls, as in `sew Wheel to Side.1 1:left 8 apart, Side.2 1:right 8 apart`.
- To let a panel stand out from a surface, such as a fin, name the row that you sew, as in `sew Fin 1 to Body 5:back`.
- A strap is a panel with two sewn ends. Write its two seams as for a handle.

### Box example

This truck is a closed box with a window and four wheels:

```crochet
color red #c8322b
color glass #9fd3e6
color black #222222

piece Floor @red panel
1: 10 sc in ch 10 (10)
2-18: sc across (10)

piece End x2 @red panel
1: 10 sc in ch 10 (10)
2-8: sc across (10)

piece Side x2 @red panel
1: 18 sc in ch 18 (18)
2-8: sc across (18)

piece Lid @red panel
1: 10 sc in ch 10 (10)
2-18: sc across (10)

piece Window @glass panel
1: 6 sc in ch 6 (6)
2-3: sc across (6)

piece Wheel x4 @black
1: 6 sc in mc (6)
2: inc x6 (12)

top Floor 9
front Floor 1
sew End 1 to Floor 1 up, 18 up
sew Side 1 to Floor 1-18:left up, 1-18:right up
sew Lid 1 to End.1 back
sew Window to End.1 5-6:front
sew Wheel to Side.1 1:left 6 apart, Side.2 1:right 6 apart
```

## Seams

A seam names the piece that you attach, and then one place for each copy of it. `sew Arm to Body 16:left, 16:right` sews the first arm to the left side of round 16 and the second arm to its right side. The page finds the stitches on each side, so do not calculate their numbers.

| Place | Meaning |
| --- | --- |
| `Body` | The last round |
| `Body 16` | The whole round 16, such as a neck or the start of a piece |
| `Body 16:left` | The stitch of round 16 that faces the left side |
| `Body 9-12:left` | The left side of rounds 9 to 12 |
| `Body 12:front 5 apart` | Two places in round 12, on both sides of the middle of the front, with 5 stitches between them |
| `Body 9-12:left 4 wide` | 4 stitches around the middle of the left side |
| `Body 16:3` or `Body 16:3-6` | Stitch 3 of round 16, or its stitches 3 to 6 |
| `Body 16:34-2` | From stitch 34 past the end of the round to stitch 2 |
| `Body 9-12:17-20` | Stitches 17 to 20 on rounds 9 to 12, with numbers that count along round 9 |
| `Arm.2` | The second copy of a piece, which you must name when another piece attaches to it |

- The piece that a seam names first attaches by its last round. When its round 1 is the attached end, write `sew Head 1 to Body`.
- A flat circle attaches by its last round, too, so its round 1 faces out. To put a second circle on top of it, write `sew Pupil to Eye 1`.
- A place without a name is on the same piece and the same copy as the place before it, as in `sew Spike to Head 9-12:back, Body 3-6:back, 8-11:back`.
- The number of places must match the number of copies. A place such as `Body 12:front 5 apart` counts as two, and the first copy takes the left one. To attach the copies on separate lines, name each one, as in `sew Arm.1 to Body 16:left`.
- Attach the small piece to the large one. The page places each piece by its first seam, at the middle of the place. A second seam of the same piece counts only when it attaches the other end, as on a handle. The seam that closes a ring does not count as one of these seams. The page reports every other seam between pieces that are already joined. So write only one of `sew Head to Body` and `sew Body to Head`, never both.
- Three kinds of pieces have a flat end with a long side: a panel, a tube with `stuff 0%`, and a piece with only a few rounds around a chain. The long side of the end follows the round when the place has at least as many stitches as rounds, such as `Body 10:left` or `Body 9-12:left 4 wide`. It crosses the rounds when the place has more rounds than stitches, such as `Body 9-12:left`.
- Give every piece except the main one a seam. A piece without one lies beside the object.

### Top and front

Write one top line and one front line in every pattern, also in one without a seam. The page turns the finished object as they say, and it needs both to find the sides. Both name a place on the main piece by its number, and they depend on whether that piece stands upright or lies in the finished object:

- An upright piece has round 1 or the last round at its upper end. Name that round as the top, and a stitch of a middle round as the front, as in `top Body 18` and `front Body 12:1`. A mug that starts at the bottom has its last round at the top, and a hat that starts at the crown has the line `top Hat 1`.
- A lying piece has round 1 or the last round at its front end. Examples are a head that starts at the snout and the body of an animal that stands on four legs. Name that round as the front, and a stitch of the middle one of the widest rounds as the top. With rounds 8 to 12 as the widest rounds, write `front Body 1` and `top Body 10:1`.

The widest rounds are the rounds with the highest count. When two of them are in the middle, name both in the top line of a lying piece, as in `top Body 8-9:1` for the widest rounds 7 to 10. A stitch of another round in that line tilts the whole object.

The top and the front must face different ways. So never name the same place in both lines, two whole rounds of one piece, or two stitches on the same side or on opposite sides of a piece. Only a panel takes two whole rows, a middle row in one line and row 1 or the last row in the other line. When the main piece is a flat circle, name round 1 as the top and a stitch as the front, never the other way around.

When the main piece has copies, name the first one in both lines, as in `top Arm.1 12`.

Stitch 1 fits when every stitch of the round looks the same. These pieces need another stitch:

- When an upright piece has a face or a belly in another color, name the stitches of that part, as in `front Body 8:9-14`.
- When a lying piece has a face in another color, name the stitches of that part in the top line, as in `top Head 10:9-14`. The face is then on the upper side.
- When a lying piece has a belly in another color, name the stitches on the opposite side of the round in the top line. The belly then faces down. Add half of the count of the round, rounded down, to the first and the last stitch of the belly. When a result is higher than the count, subtract the count from it. With the belly in stitches 9 to 14 of round 10, which has 24 stitches, write `top Body 10:21-2`.
- When the piece starts from a chain, stitch 1 lies at one end of the chain. The middle of a long side is near stitch 1 + N / 4 of round 1, where N is the count of that round. With 36 stitches, write `front Body 1:10`.
- When the piece is a ring, such as a donut or a wreath, take both lines from the "Ring" section.
- When the piece is a panel, take both lines from the "Panels" section.

### Sides

The sides are `up`, `down`, `front`, `back`, `left`, and `right`. They are the sides of the finished object as the viewer sees it, on the main piece and on every sewn piece. The rounds count from round 1 of the piece, so look up which end of the piece is round 1 before you choose a round.

| Written pattern | Upright piece | Lying piece |
| --- | --- | --- |
| "eyes between rounds 8 and 9, 5 stitches apart" | `Head 8-9:front 5 apart` | `Head 8-9:up 5 apart` |
| "ears on both sides, over rounds 4 to 7" | `Head 4-7:left, 4-7:right` | `Head 4-7:left, 4-7:right` |
| "nose at the front", "button in the middle of the front" | `Head 10:front` | `Head 1` |
| "two legs at the front", "four legs under the body" | `Body 4:front 4 apart` | `Body 5:down 4 apart, 14:down 4 apart` |
| "tail at the back" | `Body 4:back` | `Body` |
| "leaf on top" | `Pumpkin` | `Pumpkin 9:up` |

When the written pattern does not tell the distance between two places, choose one and mark it as a guess.

The ends of a piece are whole rounds, not sides:

- An upright piece does not have the sides `up` and `down`. When its round 1 is at the top, write `Body 1` for its upper end.
- A lying piece does not have the sides `front` and `back`.
- An arm that points to the left or to the right does not have the sides `left` and `right`.

### Pose

A sewn piece points straight away from the surface under it. Steps after a place turn it from there, and each place has its own steps: `sew Arm to Body 16:left down 60, 16:right down 60 front 20`. Both places of `Body 4:front 4 apart front 70` take the same steps.

- `up`, `down`, `front`, `back`, `left`, and `right` lean the piece in that direction, by 0 to 180 degrees. A lean stops when the piece points in its direction, so `down` without a number points it straight down.
- `turn Head 8:1 front` spins the piece around its own axis until that place on it faces that side. Name the attached piece, and write its stitch as a number.
- `turn 90` spins the piece by 0 to 360 degrees, clockwise when you look at the seam from outside.
- The page does not simulate gravity, so arms that hang, legs that point forward, and branches that point up need a pose.

### Handle

A handle, a strap, or a loop attaches by both ends. Write one seam for its round 1 and one seam for its last round. The page bends the piece from one place to the other.

| Piece | Seam of round 1 | Seam of the last round |
| --- | --- | --- |
| The handle of a mug | `sew Handle 1 to Cup 17:right` | `sew Handle to Cup 9:right` |
| A handle over the opening of a basket | `sew Handle 1 to Basket 20:left` | `sew Handle to Basket 20:right` |

- The handle of a mug needs about one and a half times as many rounds as lie between its two places. A handle over an opening of N stitches needs about 2 N / 3 rounds. The page reports a piece that is too short, and it then attaches only the end of the first seam.
- A piece whose ends are on opposite sides leads over the top. A piece with both ends on one side stands away from that side. A pose after a place leans only that end, so write the same pose after both places to lead the whole piece another way, such as `down` under the bottom.
- Two handles of a bag, each with both ends on one side, need stitch numbers and the pose `up`. When the last round has 40 stitches and stitch 1 faces the front, write `sew Handle.1 1 to Bag 20:36 up` and `sew Handle.1 to Bag 20:6 up` for the handle at the front, and `sew Handle.2 1 to Bag 20:16 up` and `sew Handle.2 to Bag 20:26 up` for the one at the back.

### Ring

A donut, a wreath, or the ring of a teether is a tube whose two ends meet. Write its rounds as one piece, and join its last round to its own round 1 with a seam such as `sew Donut to Donut 1`. The page then draws a closed ring with a hole.

- The seam closes every copy of the piece, so write it one time, also for a piece with `x2`. It does not take a pose.
- The piece needs at least 3 rounds. When the written pattern starts with a chain of 36 stitches that is joined into a ring, write `1: 36 sc in mc`.
- The seam does not attach the ring to another piece. A ring that is not the main piece needs a second seam for that, such as `sew Ring to Head 1 turn Ring 1:1 front` for a loop on top of a head whose round 1 faces up. The turn makes the hole of a thin ring face the viewer.

The page closes the tube in one of two ways:

| Tube | Ring | Lines |
| --- | --- | --- |
| Wide and short, such as 36 to 60 stitches for 18 rounds | A donut. The tube folds, and its two edges meet in the hole. The rounds on one side of the widest rounds face up, and the ones on the other side face down. | `top Donut 14` and `front Donut 9:1` |
| Thin and long, such as 12 stitches for 40 rounds | A wreath. The tube bends, and its two ends meet. The rounds follow each other clockwise around the hole. | `top Wreath 1` and `front Wreath 1:1` |

- In the top line of a donut, name a round from the middle of the rounds that face up. For icing in rounds 10 to 18, write `top Donut 14`. The front line names a stitch of the middle one of the widest rounds.
- The lines in the table hang a wreath with round 1 at the top, and its hole faces the viewer. For a wreath that lies on a table, write `top Wreath 1:1` and `front Wreath 1`.
- Sew parts to the upper side of a donut at a round that faces up, as in `sew Sprinkle to Donut 14:front, 14:back`. Sew parts to the front of a wreath at the front of a round. With 40 rounds, `sew Flower to Wreath 1:front, 21:front` puts one flower at the top and one at the bottom.
- A donut that is not the main piece attaches by the side that holds the round in its seam. Name a round from the middle of the rounds that face the other piece, not round 1 or the last round, because both can lie on the same side. For icing in rounds 10 to 18, write `sew Donut 5 to Plate 1`, so that the icing faces away from the plate. For icing in rounds 1 to 9, write `sew Donut 14 to Plate 1`.

### Inside a hollow object

A piece inside a hollow object, such as a plant in a pot or the coffee in a mug, attaches to a whole round of that object. The piece starts at the height of the round and points through the opening. When the opening is the last round, name a round that is at least 1 higher than half of the number of rounds. In a pot of 10 rounds, name round 6 or a later one. In a pot of 11 rounds, name round 7 or a later one. A piece on an earlier round points the other way.

For a cactus in a pot of 10 rounds, write `sew Cactus to Pot 8`. For the flat circle of the coffee in a mug of 18 rounds, write `sew Coffee to Cup 15`.

### Sewn head

An upright head does not need a turn when it starts with a magic circle, ends at the neck, and does not have a face in another color. Write `sew Head to Body`, or `sew Head to Body 4:up up` on a lying body, and name the sides of the head for its eyes and ears. The surface of a lying body slopes near its front end, and the second `up` keeps the head upright there.

Three kinds of heads need a turn, so that the right part faces the front:

| Head | Seam |
| --- | --- |
| It is upright and has a face in another color, such as in stitches 9 to 14 of round 8 | `sew Head to Body turn Head 8:9-14 front` |
| It starts from a chain, such as with 24 stitches in round 1, and a long side is its face | `sew Head to Body turn Head 1:7 front` |
| It starts at the snout, such as with rounds 8 to 12 as its widest rounds | `sew Head 10:1 to Body turn Head 1 front` |

Find the stitch of a long side as for the front line of a piece that starts from a chain.

A head that starts at the snout lies, also on an upright body. Attach it by a stitch of the middle one of its widest rounds, which becomes its lower side. When two rounds are in the middle, name both, as in `Head 8-9:1` for the widest rounds 7 to 10. A stitch of another round tilts the nose up or down. On a lying body, add `up` to keep the head level, as in `sew Head 10:1 to Body 4:up up turn Head 1 front`.

Stitch 1 fits when no side of the head has another color. Otherwise, find the stitch from the part in another color:

1. Look at the part in the round that you sew. Only when the part is not in that round, look at it in one of its own rounds. Take the middle of the first and the last stitch of the part there. When the part runs past the end of the round, add the count of that round to the last stitch before you take the middle.
2. When you looked at another round, multiply the middle by the count of the round that you sew. Then divide the result by the count of the round that you looked at.
3. A chin, a throat, or an underside faces down, so keep the result. A face, a blaze, or another part of the upper side faces up, so add half of the count of the round that you sew, rounded down.
4. Round the result to a whole number. When it is halfway between two stitches, name both. When a stitch number is higher than the count of the round that you sew, subtract that count from it.

The head in the first two rows has 24 stitches in round 10. The head in the other rows has 18 stitches in round 4 and 30 stitches in round 10. Round 10 is the middle one of the widest rounds of both heads, and the parts in round 4 do not reach round 10.

| Part in another color | Result | Seam |
| --- | --- | --- |
| Underside in stitches 9 to 14 of round 10 | 11.5 | `sew Head 10:11-12 to Body turn Head 1 front` |
| Face in stitches 9 to 14 of round 10 | 11.5 + 12 = 23.5 | `sew Head 10:23-24 to Body turn Head 1 front` |
| Chin in stitches 7 to 12 of round 4 | 9.5 x 30 / 18 = 15.8 | `sew Head 10:16 to Body turn Head 1 front` |
| Chin in stitches 16 to 3 of round 4 | 18.5 x 30 / 18 = 30.8 | `sew Head 10:1 to Body turn Head 1 front` |
| Blaze in stitches 7 to 12 of round 4 | 15.8 + 15 = 30.8 | `sew Head 10:1 to Body turn Head 1 front` |

Do not name every stitch of the part, because a wide place can sink the head into the body.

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
| "Row 1: ch 13, sc in 2nd ch from hook and across (12)" | `1: 12 sc in ch 12` in a piece with `panel` |
| "Rows 2-8: ch 1, turn, sc in each st across" | `2-8: sc across` in a piece with `panel` |
| "in back loops only" | `BLO sc around` |
| "make 2" | `piece Ear x2` |
| "sew the last round to the first round", "sew both open edges together" around a hole | `sew Donut to Donut 1` |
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
| A band that is worked in rows of 8 stitches for 60 rows, with its two ends sewn together | `1: 60 sc in mc`, then `2-8: sc around` |
| A flat square with corners that is worked in rounds from its center, with 12 stitches on each side | A panel with 12 stitches and 12 rows |
| Two legs that are crocheted together into a body of 36 stitches | A separate body that starts with `1: 36 sc in ch 18`, and the legs sewn to the two ends of its round 1, as in `sew Leg to Body 1:left down, 1:right down` |
| An open end that is pressed flat and closed with "sc through both layers" | Leave that round out, and sew the round before it, such as `sew Arm to Body 16:left, 16:right` |
| Stitches that a round leaves unworked for later | Work the round over every stitch, and start the later part as its own piece |
| Safety eyes and buttons | A small flat piece, such as `1: 4 sc in mc` with `stuff 0%` |
| Embroidery, wire, hair, and glued parts | Leave them out, or make a small piece when the object looks wrong without them |

When a part has no replacement, leave it out and say so in a comment. The page accepts at most 20,000 characters, 20,000 stitches, 1,000 stitches in one round, and 100 pieces. The totals of stitches and pieces count every copy. Each stitch of a panel counts twice.

## Stitch check

Check every round before you answer:

1. Add up what the round uses, with the numbers from the table of stitches. The sum must be the count of the round before.
2. Add up what the round makes. The sum is the count of this round, so write it at the end of the line in parentheses.
3. Compare the count with the one in the written pattern. When the two differ, look for a misread repeat first. If the written pattern itself is wrong, choose the stitches that make this round and the next one fit, and mark the change as a guess.

For example, `(2 sc, dec) x6` uses 6 x 4 = 24 stitches and makes 6 x 3 = 18. So it fits only after a round of 24.

Then check the seams. Each round must exist on its piece, and each name must match its piece. Each seam must have one place for each copy, except a seam that closes a ring. The pattern must have a top line and a front line.

## Examples

### Toy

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
sew Wing to Body 10:left down 70, 10:right down 70
sew Beak to Body 11:front
sew Eye to Body 12:front 5 apart
```

### Hollow object

This written pattern uses US terms, too:

```text
CACTUS IN A POT
Pot (terracotta, worked from the bottom up)
Rnd 1: 6 sc in magic ring (6)
Rnd 2: 2 sc in each st (12)
Rnd 3: *sc 1, inc* x 6 (18)
Rnd 4: *sc 2, inc* x 6 (24)
Rnd 5: sc in back loops only (24)
Rnd 6: *sc 3, inc* x 6 (30)
Rnds 7-10: sc in each st (30). Fasten off. Do not stuff.
Cactus (green, worked from the top down)
Rnds 1-4: as for the pot (24)
Rnds 5-16: sc in each st (24). Stuff firmly. Fasten off, leaving a tail.
Arms (green, make 2)
Rnd 1: 6 sc in magic ring (6)
Rnd 2: *sc 1, inc* x 3 (9)
Rnds 3-7: sc in each st (9). Stuff lightly. Fasten off, leaving a tail.
Flower (pink)
Rnd 1: 6 sc in magic ring (6). Fasten off, leaving a tail.
Put the cactus into the pot and sew it to the inside of Rnd 8. Sew the arms
to the sides, one at Rnd 8 and one at Rnd 10. Both arms point up. Sew the
flower on top.
```

This is the answer:

```crochet
color terracotta #c0622f
color green #3f8f46
color pink #f08cb4

piece Pot @terracotta
1: 6 sc in mc (6)
2: inc x6 (12)
3: (sc, inc) x6 (18)
4: (2 sc, inc) x6 (24)
5: BLO sc around (24)
6: (3 sc, inc) x6 (30)
7-10: sc around (30)

piece Cactus @green
1: 6 sc in mc (6)
2: inc x6 (12)
3: (sc, inc) x6 (18)
4: (2 sc, inc) x6 (24)
5-16: sc around (24)

piece Arm x2 @green stuff 40%
1: 6 sc in mc (6)
2: (sc, inc) x3 (9)
3-7: sc around (9)

piece Flower @pink stuff 0%
1: 6 sc in mc (6)

// The pot starts at the bottom, so its last round is the top.
top Pot 10
front Pot 8:1
sew Cactus to Pot 8
// GUESS: the arms point up at a slant
sew Arm to Cactus 8:left up 60, 10:right up 60
sew Flower to Cactus 1
```

## Written pattern

