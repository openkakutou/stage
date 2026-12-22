---
status: done
depends_on: []
---
# The ground line and the defaults of a 3D stage

## Description
On a stage made of a 3D model, Ikemen GO replaces the `.def`'s `zoffset` by one worked out from the model's place (src/stage.go:1526-1527 @ 54d4148a):
```
posMul  = tan(fov/2) * -offset.z / (H/2)
zoffset = int(H/2 - offset.y/posMul - yshift*H/2)      H = localcoord height
```
The library ignores it (`resolveZOffset`, parser.go): the fighters' ground is wrong on 31 of the 32 such stages of the `ikemen-quick-versus` collection, and on the 10 Marvel vs Capcom 2 ones the fighters are almost wholly below the screen (scoping of game#135, 2026-12-22). A key that is absent also reads as 0 where Ikemen GO has a default: fov 40, near 0.1, far 10000 (src/camera.go:91), model scale 1 (src/model.go:422).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] `ZOffset` is Ikemen GO's on the 32 stages, a 2D stage keeping its own
- [x] The absent keys have Ikemen GO's defaults, and a save writes none that was absent

## Result
`BGdef.ResolvedZOffset` is Ikemen GO's on the 32 stages, the same values as the renderer checked against it; 31 change, the ten Marvel vs Capcom 2 ones from 660 to 431. `Stage.Written3D` tells the written keys from the absent ones. Not handled: `environmentintensity`, 1 by default in Ikemen GO when an environment is given; no stage of the collection has one.
