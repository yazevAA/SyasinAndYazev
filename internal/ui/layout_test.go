package ui

import (
	"image"
	"testing"

	e "rubezh/internal/engine"
)

func TestScreenToCellRoundTrip(t *testing.T) {
	for x := 0; x < e.GridW; x++ {
		for y := 0; y < e.GridH; y++ {
			r := cellRect(e.Pos{X: x, Y: y})
			c := image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
			p, ok := screenToCell(c.X, c.Y)
			if !ok || p != (e.Pos{X: x, Y: y}) {
				t.Fatalf("%d,%d -> %v %v", x, y, p, ok)
			}
		}
	}
	if _, ok := screenToCell(BoardX0-3, BoardY0+5); ok {
		t.Fatal("левее поля")
	}
	if _, ok := screenToCell(SideX+10, BoardY0+5); ok {
		t.Fatal("в боковой панели")
	}
}

func TestBoardFitsScreen(t *testing.T) {
	r := cellRect(e.Pos{X: e.GridW - 1, Y: e.GridH - 1})
	if r.Max.X > SideX || r.Max.Y > ScreenH-60 {
		t.Fatalf("поле не помещается: %v", r)
	}
}
