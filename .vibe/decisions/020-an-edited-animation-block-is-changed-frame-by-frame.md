---
date: 2026-12-24
status: accepted
---
# An edited animation block is changed frame by frame

**Context:** Backlog item 050. Decision `019` wrote an edited `[Begin Action N]` block again whole, losing its comments and `Clsn` lines. The stage editor now edits animations.

**Decision:** The frames of the baseline and of the asked animation are matched (longest common run of equal frames, then the frames left between two matches paired in order as changed in place; the surplus is added or removed). A frame kept keeps its line; a frame changed is written again on its own line with its indentation and trailing comment; a frame added is one line before the lines (comments, `Clsn`) of the frame it precedes, or after the last frame; a frame removed takes its line and the `Clsn` lines directly above it. `Loopstart` lines stay where they are when the block already reads with the loop point asked, else they are removed and one is written before the frame at the loop point. The block made is parsed and must give the animation asked for; if not, the block is written whole as before.

**Reason:** the same rules as `character`'s `.air`: one edit, one line, nothing else lost. The read-back keeps the matching honest for odd blocks (a loop marker after the last frame, malformed lines).

**Rejected:** matching frames by position (a frame inserted at the start would rewrite every line).
