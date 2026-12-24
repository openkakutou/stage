package stage

import (
	"strings"
	"testing"
)

const commentedAnimation = "[BGDef]\nspr = a.sff\n\n[BG fire]\ntype = anim\nactionno = 3\n\n; the fire\n[Begin Action 3]\n; first frame\nClsn2Default: 1\n0,0, 0,0, 5 ; first\nLoopstart\n0,1, 2,3, 5, H, A\nClsn1: 1\n  Clsn1[0] = 0,0,1,1\n0,2, 0,0, 7\n\n[Begin Action 4]\n1,0, 0,0, 2\n"

func editAnimation(t *testing.T, edit func(a *BGAnimation)) string {
	t.Helper()
	return saveEdit(t, commentedAnimation, func(s *Stage) {
		a := s.Animations[3]
		edit(&a)
		s.Animations[3] = a
	})
}

func TestSerializeDef_FrameTimeEdited_ChangesItsLineAndKeepsItsComment(t *testing.T) {
	got := editAnimation(t, func(a *BGAnimation) { a.Frames[0].Time = 9 })
	wantText(t, got, strings.Replace(commentedAnimation, "0,0, 0,0, 5 ; first", "0,0, 0,0, 9 ; first", 1))
}

func TestSerializeDef_FrameSpriteOffsetFlipAndBlendEdited_ChangeTheirLineOnly(t *testing.T) {
	got := editAnimation(t, func(a *BGAnimation) {
		a.Frames[1].Sprite = SpriteRef{Group: 4, Image: 1}
		a.Frames[1].OffsetX = -6
		a.Frames[1].FlipH = false
		a.Frames[1].FlipV = true
		a.Frames[1].Blend = "S"
	})
	wantText(t, got, strings.Replace(commentedAnimation, "0,1, 2,3, 5, H, A", "4,1, -6,3, 5, V, S", 1))
}

func TestSerializeDef_FrameAdded_IsOneLineAndKeepsEveryComment(t *testing.T) {
	got := editAnimation(t, func(a *BGAnimation) {
		a.Frames = append(a.Frames, BGAnimFrame{Sprite: SpriteRef{Group: 0, Image: 3}, Time: 4})
	})
	wantText(t, got, strings.Replace(commentedAnimation, "0,2, 0,0, 7\n", "0,2, 0,0, 7\n0,3, 0,0, 4\n", 1))
}

func TestSerializeDef_FrameInsertedInTheMiddle_GoesBeforeTheLinesOfTheFrameItPrecedes(t *testing.T) {
	got := editAnimation(t, func(a *BGAnimation) {
		inserted := BGAnimFrame{Sprite: SpriteRef{Group: 9, Image: 9}, Time: 1}
		a.Frames = []BGAnimFrame{a.Frames[0], a.Frames[1], inserted, a.Frames[2]}
	})
	// The Clsn lines above the third frame stay with it.
	wantText(t, got, strings.Replace(commentedAnimation, "Clsn1: 1\n", "9,9, 0,0, 1\nClsn1: 1\n", 1))
}

func TestSerializeDef_FrameRemoved_TakesItsLineAndItsClsnLines(t *testing.T) {
	got := editAnimation(t, func(a *BGAnimation) { a.Frames = []BGAnimFrame{a.Frames[0], a.Frames[1]} })
	wantText(t, got, strings.Replace(commentedAnimation, "Clsn1: 1\n  Clsn1[0] = 0,0,1,1\n0,2, 0,0, 7\n", "", 1))
}

func TestSerializeDef_FramesReordered_KeepTheOtherLines(t *testing.T) {
	got := editAnimation(t, func(a *BGAnimation) {
		a.Frames[1], a.Frames[2] = a.Frames[2], a.Frames[1]
	})
	if !strings.Contains(got, "; the fire\n[Begin Action 3]\n; first frame\nClsn2Default: 1\n0,0, 0,0, 5 ; first\n") {
		t.Errorf("comments before the first frame were lost:\n%s", got)
	}
	if !strings.Contains(got, "[Begin Action 4]\n1,0, 0,0, 2\n") {
		t.Errorf("another block was touched:\n%s", got)
	}
}

func TestSerializeDef_LoopstartMoved_MovesItsLineOnly(t *testing.T) {
	got := editAnimation(t, func(a *BGAnimation) { a.LoopStart = 2 })
	want := strings.Replace(commentedAnimation, "Loopstart\n0,1, 2,3, 5, H, A\nClsn1: 1\n  Clsn1[0] = 0,0,1,1\n0,2, 0,0, 7\n", "0,1, 2,3, 5, H, A\nClsn1: 1\n  Clsn1[0] = 0,0,1,1\nLoopstart\n0,2, 0,0, 7\n", 1)
	wantText(t, got, want)
}

func TestSerializeDef_LoopstartRemoved_RemovesItsLine(t *testing.T) {
	got := editAnimation(t, func(a *BGAnimation) { a.LoopStart = 0 })
	wantText(t, got, strings.Replace(commentedAnimation, "Loopstart\n", "", 1))
}

func TestSerializeDef_FrameInsertedBeforeLoopstart_KeepsTheLoopOnItsFrame(t *testing.T) {
	got := editAnimation(t, func(a *BGAnimation) {
		inserted := BGAnimFrame{Sprite: SpriteRef{Group: 9, Image: 9}, Time: 1}
		a.Frames = []BGAnimFrame{inserted, a.Frames[0], a.Frames[1], a.Frames[2]}
		a.LoopStart = 2
	})
	if !strings.Contains(got, "9,9, 0,0, 1\n; first frame\nClsn2Default: 1\n0,0, 0,0, 5 ; first\nLoopstart\n0,1,") {
		t.Errorf("unexpected block:\n%s", got)
	}
}

func TestSerializeDef_AnimationNeverEdited_StaysByteForByte(t *testing.T) {
	got := saveEdit(t, commentedAnimation, func(s *Stage) { s.CameraBounds.High = -5 })
	if !strings.Contains(got, commentedAnimation[strings.Index(commentedAnimation, "; the fire"):]) {
		t.Errorf("an animation block was touched by an edit of the camera:\n%s", got)
	}
}
