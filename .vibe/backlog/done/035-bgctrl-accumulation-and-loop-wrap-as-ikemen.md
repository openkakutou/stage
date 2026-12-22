---
status: done
depends_on: []
---
# Background controllers accumulate and keep their state as Ikemen GO

## Description
Three differences with Ikemen GO (commit 54d4148a) remain in `ResolveBGCtrlState` after item 033 (decision 016):
- `posadd` and `veladd` add once here, while Ikemen GO adds on every tick the controller is active (src/stage.go:1829-1850, runBgCtrl).
- The state is rebuilt from the defaults at each group loop period here, while Ikemen GO keeps it across the wrap: the real stage EXShadowPokemonGym (testdata/mugen-real-bgctrl-visible-stage.def) differs from tick 201, and bgctrl_resolve_test.go pins the current behaviour at tick 201.
- An explicit `looptime = 0` on a group, or `0` as a controller's third `time` field, disables the controller in Ikemen GO (src/stage.go:1832) but reads here as "no loop": `BGCtrlDef.LoopTime` cannot tell 0 from absent.

Found while framing item 033 (2026-12-21).

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility; Ikemen GO is the reference.

## Acceptance Criteria
- [x] `posadd` and `veladd` add on every active tick, as in Ikemen GO (cited)
- [x] The state carries over the group loop wrap as in Ikemen GO, and EXShadowPokemonGym matches Ikemen GO after tick 201
- [x] An explicit `looptime = 0` disables the controller, while an absent looptime still means no loop

## Result
The controllers are played tick by tick (decision 018): accumulation, state kept across the loop, `looptime = 0`. Compared with the real program on stages derived from EXShadowPokemonGym and Training, before, after one loop and after four. On EXShadowPokemonGym itself the layers concerned change no pixel, and no stage of the collection uses the other cases.
