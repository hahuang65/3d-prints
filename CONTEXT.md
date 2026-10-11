# Context — Domain Glossary

Shared vocabulary for this repo of 3D-printable products. One term per entry,
definitions only — no implementation details or specs.

## Caterham Seven
Lightweight British roadster. The user runs a **420R S3**; "S3" is the
narrow/standard chassis (as opposed to the wider "SV").

## Windscreen
The full-width, gently curved laminated-glass front screen in an aluminium
frame, carried on two **stanchions**. Removable for track use. (British
"windscreen" = US "windshield" — used interchangeably here.)

## Aeroscreen
A small GRP wind deflector fitted in place of the **windscreen** for track days.
Not the object this mount holds.

## Stanchion
One of the two flat steel plates that carry the **windscreen**: a long arm
(bolted to the frame along a row of holes) widening to a triangular foot that
normally bolts to the **scuttle**. The foot has a **triangular cutout** — a
triangular through-hole used, in this project, as the hanging feature: the wall
mount's **arm** passes through it so the screen hangs by its two stanchions,
keeping all load off the glass and frame.

## Arm (mount)
The load-bearing limb of a wall bracket. Because the **stanchion**'s triangular
cutout faces *perpendicular* to the wall, the arm projects out from the wall and
then turns 90° into a sideways **peg** that passes through the cutout. The peg is
a cylinder with a slightly larger-diameter **collar** at its outer end (a *lip*):
the inverted screen's cutout drops over the peg and hangs on it, and the collar
keeps the stanchion from sliding off the end. The screen hangs from two arms
(one per stanchion, on two identical brackets).

## Scuttle
The body panel behind the bonnet that the **stanchion** feet bolt to on the car.
Referenced only to describe the stanchion — not part of the mount.

## Print planning

### Print Next
The web application through which the **household** searches **model sources** and manages its **print queue** and **print history**.

### Household
The family members who share one password, one **print queue**, and one **print history**.
Individual household members do not have separate identities, accounts, or queues.

### Print queue
The household’s shared, ordered list of **queue entries** waiting to be printed.
The first unfinished entry is the next print, and new or requeued entries join at the end.

### Queue entry
A selected 3D model or print profile in the **print queue**.
It keeps its **source link** and can also identify a specific printable file or profile when the model source exposes one.
Removing an unfinished entry does not add it to **print history**.

### Model source
A service where printable 3D models are published and discovered.
MakerWorld, Printables, and Thingiverse are the initial model sources.

### Integrated search
One search that presents matching models from multiple **model sources** inside the application.
One **search connector** can fail without preventing the other model sources from returning results.

### Search connector
The source-specific integration that retrieves results from one **model source** for **integrated search**.
A connector can fail independently because model sources expose different interfaces and can change them without notice.

### Source link
The original model or print-profile address supplied by its **model source**.
It is the durable fallback when a native printing application cannot open the entry directly and lets models from other sources enter the **print queue** manually.

### Print history
The record of completed **queue entries**.
Requeuing keeps the completed record and creates a new queue entry; permanent deletion removes the completed record.

### Priority order
The visible order of unfinished **queue entries**.
The first entry is the next print; there are no separate priority labels.

### Reorder mode
A temporary, touch-first view for dragging **queue entries** into a new **priority order**.
Selecting Done saves the order and returns the queue to its normal opening and scrolling behavior.

### Example dialogue

**User:** “Search all model sources for a cable clip and add that MakerWorld print profile to my print queue.”

**Developer:** “The new queue entry is last in the print queue and keeps its source link, so opening it can use Bambu Handy when the device supports that handoff.”
