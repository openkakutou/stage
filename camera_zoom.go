package stage

// CameraZoom is the camera's zoom settings in effect for a stage, with
// Ikemen GO's defaults and its autozoom rules applied (src/camera.go:78-93,
// src/stage.go:1392-1441 @ 54d4148a), so a consumer needs no rule of its own.
type CameraZoom struct {
	// StartZoom is the zoom at the start of a round.
	StartZoom float64
	// ZoomIn and ZoomOut are the largest and smallest zoom the camera
	// reaches. Ikemen GO's camera also raises ZoomIn to ZoomOut when it is
	// the lower (camera.go:144); that is left to the consumer.
	ZoomIn, ZoomOut float64
	// AnchorBottom is whether the zoom keeps the bottom of the screen fixed.
	AnchorBottom bool
	// InDelay is the delay before zooming in, in ticks. InSpeed and OutSpeed
	// are the speed factors of zooming in and out; a value below 0 or from 1
	// up applies no damping (camera.go:626-640).
	InDelay           float64
	InSpeed, OutSpeed float64
	// BoundHighZoomDelta is how the top bound follows the zoom (camera.go:712).
	BoundHighZoomDelta float64
}

// autoZoomZoomOut is Ikemen GO's LegacyZoomMin (camera.go:124): the zoom-out
// autozoom gives a stage whose zoomout is 1. Its LegacyZoomMax, 1, leaves
// zoomin as it is.
const autoZoomZoomOut = 5.0 / 8.0

// ResolveCameraZoom returns the zoom settings Ikemen GO ends up with for b.
// Without AutoZoom, an absent key takes its default: start zoom 1, delay 0,
// speeds 1, bound-high zoom delta 0, anchor at the top. With AutoZoom, a
// ZoomIn or ZoomOut equal to 1 becomes 1 or 5/8, and an absent key takes the
// autozoom value instead: anchor at the bottom, delay 25, speeds 0.4,
// bound-high zoom delta 1; a written key always wins (stage.go:1423-1441).
func ResolveCameraZoom(b BGdef) CameraZoom {
	zoom := CameraZoom{
		StartZoom: 1,
		ZoomIn:    b.ZoomIn,
		ZoomOut:   b.ZoomOut,
		InSpeed:   1,
		OutSpeed:  1,
	}
	if b.AutoZoom {
		if zoom.ZoomOut == 1 {
			zoom.ZoomOut = autoZoomZoomOut
		}
		zoom.AnchorBottom = true
		zoom.InDelay = 25
		zoom.InSpeed = 0.4
		zoom.OutSpeed = 0.4
		zoom.BoundHighZoomDelta = 1
	}
	if b.StartZoom != nil {
		zoom.StartZoom = *b.StartZoom
	}
	if b.ZoomAnchorBottom != nil {
		zoom.AnchorBottom = *b.ZoomAnchorBottom
	}
	if b.ZoomInDelay != nil {
		zoom.InDelay = *b.ZoomInDelay
	}
	if b.ZoomInSpeed != nil {
		zoom.InSpeed = *b.ZoomInSpeed
	}
	if b.ZoomOutSpeed != nil {
		zoom.OutSpeed = *b.ZoomOutSpeed
	}
	if b.BoundHighZoomDelta != nil {
		zoom.BoundHighZoomDelta = *b.BoundHighZoomDelta
	}
	return zoom
}
