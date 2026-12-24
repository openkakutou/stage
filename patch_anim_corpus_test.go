package stage

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// lineDifference counts the lines only the saved text has and the lines only
// the original has (as multisets).
func lineDifference(before, after string) (added, removed []string) {
	counts := map[string]int{}
	for _, line := range strings.Split(before, "\n") {
		counts[line]++
	}
	for _, line := range strings.Split(after, "\n") {
		if counts[line] > 0 {
			counts[line]--
			continue
		}
		added = append(added, line)
	}
	for _, line := range strings.Split(before, "\n") {
		if counts[line] > 0 {
			counts[line]--
			removed = append(removed, line)
		}
	}
	return added, removed
}

// TestPatchCorpus_AnimationEdits_ChangeTheirOwnLinesOnly edits one animation of
// each real stage that has one, once for each kind of edit, and checks that
// the saved file differs from the original by the frame lines edited (or the
// Loopstart line) only, and that the stage, unedited, is saved byte for byte.
func TestPatchCorpus_AnimationEdits_ChangeTheirOwnLinesOnly(t *testing.T) {
	corpusDir := os.Getenv(stageCorpusDirEnv)
	if corpusDir == "" {
		t.Skipf("%s not set: skipping the real-collection animation scan", stageCorpusDirEnv)
	}
	var files []string
	_ = filepath.WalkDir(corpusDir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.EqualFold(filepath.Ext(path), ".def") {
			files = append(files, path)
		}
		return nil
	})
	sort.Strings(files)

	type animEdit struct {
		name           string
		needs          int // frames the animation must have
		apply          func(*BGAnimation)
		added, removed int // lines the save may add and remove, at most
	}
	edits := []animEdit{
		{"time", 1, func(a *BGAnimation) { a.Frames[0].Time += 3 }, 1, 1},
		{"sprite", 1, func(a *BGAnimation) { a.Frames[0].Sprite.Image++ }, 1, 1},
		{"offset", 1, func(a *BGAnimation) { a.Frames[0].OffsetX += 4 }, 1, 1},
		{"flip", 1, func(a *BGAnimation) { a.Frames[0].FlipH = !a.Frames[0].FlipH }, 1, 1},
		{"blend", 1, func(a *BGAnimation) { a.Frames[0].Blend = "A" }, 1, 1},
		{"duplicate", 1, func(a *BGAnimation) {
			a.Frames = append([]BGAnimFrame{a.Frames[0]}, a.Frames...)
			if a.LoopStart > 0 {
				a.LoopStart++
			}
		}, 2, 1},
		{"remove", 2, func(a *BGAnimation) {
			a.Frames = a.Frames[1:]
			if a.LoopStart > 0 {
				a.LoopStart--
			}
		}, 1, 8},
		{"reorder", 2, func(a *BGAnimation) {
			a.Frames[0], a.Frames[1] = a.Frames[1], a.Frames[0]
			a.LoopStart = 0
		}, 3, 3},
		{"loopstart", 2, func(a *BGAnimation) {
			if a.LoopStart == 1 {
				a.LoopStart = 0
			} else {
				a.LoopStart = 1
			}
		}, 1, 1},
	}
	scanned, made := 0, map[string]int{}
	for _, file := range files {
		original, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		doc, err := ParseDocument(bytes.NewReader(original))
		if err != nil {
			continue
		}
		stage := doc.Stage
		// The first animation a drawn element uses.
		number := -1
		for _, el := range stage.Elements {
			if _, ok := stage.Animations[el.ActionNumber]; ok && el.Type == BGElementAnim {
				number = el.ActionNumber
				break
			}
		}
		if number < 0 {
			continue
		}
		scanned++
		same, err := SerializeDef(original, stage)
		if err != nil || !bytes.Equal(same, original) {
			t.Errorf("%s: the stage unedited is not saved byte for byte (%v)", file, err)
		}
		for _, edit := range edits {
			if len(stage.Animations[number].Frames) < edit.needs {
				continue
			}
			edited := stage
			edited.Animations = map[int]BGAnimation{}
			for n, a := range stage.Animations {
				a.Frames = append([]BGAnimFrame(nil), a.Frames...)
				edited.Animations[n] = a
			}
			a := edited.Animations[number]
			edit.apply(&a)
			edited.Animations[number] = a
			saved, err := SerializeDef(original, edited)
			if err != nil {
				t.Errorf("%s: %s: %v", file, edit.name, err)
				continue
			}
			made[edit.name]++
			added, removed := lineDifference(string(original), string(saved))
			if len(added) > edit.added || len(removed) > edit.removed {
				t.Errorf("%s: %s changed more lines than its own: added %q removed %q", file, edit.name, added, removed)
			}
			again, err := Parse(bytes.NewReader(saved))
			if err != nil || len(again.Animations[number].Frames) != len(a.Frames) {
				t.Errorf("%s: %s: the saved file does not read back", file, edit.name)
			}
		}
	}
	if scanned == 0 {
		t.Fatalf("no stage with an animated element under %q", corpusDir)
	}
	t.Logf("%d stages with an animation; edits made by kind: %v", scanned, made)
}
