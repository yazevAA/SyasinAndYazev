// Package ui рисует игру и обрабатывает ввод (Ebitengine).
package ui

import (
	"bytes"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"

	e "rubezh/internal/engine"
)

// Раскладка экрана.
const (
	ScreenW = 1440
	ScreenH = 860
	Cell    = 34
	BoardX0 = 8
	BoardY0 = 62
	SideX   = 1070
)

var (
	colBG       = color.RGBA{8, 11, 24, 255}
	colText     = color.RGBA{225, 230, 240, 255}
	colDim      = color.RGBA{140, 150, 170, 255}
	colAccent   = color.RGBA{255, 196, 70, 255}
	colErr      = color.RGBA{255, 90, 80, 255}
	colGood     = color.RGBA{90, 230, 140, 255}
	colPanel    = color.RGBA{18, 24, 44, 235}
	colSide     = [2]color.RGBA{{70, 160, 255, 255}, {255, 92, 80, 255}}
	colSideDark = [2]color.RGBA{{20, 50, 100, 255}, {100, 28, 24, 255}}
	colRes      = [e.NumRes]color.RGBA{
		{70, 160, 255, 255},  // кислород
		{90, 200, 90, 255},   // биомасса
		{230, 60, 60, 255},   // ракеты
		{170, 90, 230, 255},  // биодроны
		{235, 235, 235, 255}, // металл
		{255, 140, 40, 255},  // уран
		{255, 220, 60, 255},  // энергия
	}
)

type fonts struct{ small, normal, big, huge *text.GoTextFace }

var ft = loadFonts()

func loadFonts() fonts {
	reg, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		panic(err)
	}
	bold, err := text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if err != nil {
		panic(err)
	}
	return fonts{
		small:  &text.GoTextFace{Source: reg, Size: 12},
		normal: &text.GoTextFace{Source: reg, Size: 15},
		big:    &text.GoTextFace{Source: bold, Size: 20},
		huge:   &text.GoTextFace{Source: bold, Size: 44},
	}
}

func drawText(dst *ebiten.Image, s string, f *text.GoTextFace, x, y float64, c color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, f, op)
}

func drawTextCentered(dst *ebiten.Image, s string, f *text.GoTextFace, cx, y float64, c color.Color) {
	w := text.Advance(s, f)
	drawText(dst, s, f, cx-w/2, y, c)
}

func textW(s string, f *text.GoTextFace) float64 { return text.Advance(s, f) }

// wrap разбивает текст на строки не шире w.
func wrap(s string, f *text.GoTextFace, w float64) []string {
	var lines []string
	for _, para := range splitLines(s) {
		line := ""
		for _, word := range splitWords(para) {
			try := word
			if line != "" {
				try = line + " " + word
			}
			if textW(try, f) > w && line != "" {
				lines = append(lines, line)
				line = word
			} else {
				line = try
			}
		}
		lines = append(lines, line)
	}
	return lines
}

func splitLines(s string) []string {
	var out []string
	cur := ""
	for _, r := range s {
		if r == '\n' {
			out = append(out, cur)
			cur = ""
			continue
		}
		cur += string(r)
	}
	return append(out, cur)
}

func splitWords(s string) []string {
	var out []string
	cur := ""
	for _, r := range s {
		if r == ' ' {
			if cur != "" {
				out = append(out, cur)
			}
			cur = ""
			continue
		}
		cur += string(r)
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

func fillRect(dst *ebiten.Image, x, y, w, h float64, c color.Color) {
	vector.FillRect(dst, float32(x), float32(y), float32(w), float32(h), c, false)
}

func strokeRect(dst *ebiten.Image, x, y, w, h, sw float64, c color.Color) {
	vector.StrokeRect(dst, float32(x), float32(y), float32(w), float32(h), float32(sw), c, true)
}

func withAlpha(c color.RGBA, a uint8) color.RGBA {
	f := float64(a) / 255
	return color.RGBA{uint8(float64(c.R) * f), uint8(float64(c.G) * f), uint8(float64(c.B) * f), a}
}
