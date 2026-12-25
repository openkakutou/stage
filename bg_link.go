package stage

// linkOf is the index of the element that element i takes its place from, as
// Ikemen GO links them (src/stage.go:1654-1664, 1749-1756 @ 54d4148a): the
// nearest one before it without PositionLink, or the first element when they
// all have it. It is -1 for an element that follows none: one without
// PositionLink, or the first.
func linkOf(elements []BGElement, i int) int {
	if i == 0 || !elements[i].PositionLink {
		return -1
	}
	link := i - 1
	for link > 0 && elements[link].PositionLink {
		link--
	}
	return link
}

// linkedElement is element i as Ikemen GO moves it once linked: its start
// counted from the link's, the link's delta in the place of its own, and the
// link's velocity unless it writes one.
// shortcut: a "velocity = 0,0" written on a linked element reads as none, and it
// takes the link's; no stage seen writes one.
func linkedElement(elements []BGElement, i int) BGElement {
	el := elements[i]
	if !el.PositionLink {
		return el
	}
	// A linked element's own delta is never read (src/stage.go:351-353).
	el.DeltaX, el.DeltaY = 1, 1
	link := linkOf(elements, i)
	if link < 0 {
		return el
	}
	followed := &elements[link]
	el.StartX += followed.StartX
	el.StartY += followed.StartY
	if followed.PositionLink {
		return el
	}
	el.DeltaX, el.DeltaY = followed.DeltaX, followed.DeltaY
	if el.VelocityX == 0 && el.VelocityY == 0 {
		el.VelocityX, el.VelocityY = followed.VelocityX, followed.VelocityY
	}
	return el
}
