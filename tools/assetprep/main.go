// Команда assetprep приводит сгенерированные картинки из assets/raw к размерам игры.
//
//	go run ./tools/assetprep            подготовить assets/*.png
//	go run ./tools/assetprep -list      показать промпты для генерации
package main

import (
	"flag"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"rubezh/assets/meta"
)

func main() {
	list := flag.Bool("list", false, "показать промпты")
	dir := flag.String("dir", "assets", "каталог ассетов")
	flag.Parse()
	names := make([]string, 0, len(meta.Prompts))
	for n := range meta.Prompts {
		names = append(names, n)
	}
	sort.Strings(names)
	if *list {
		for _, n := range names {
			p := meta.Prompts[n]
			if strings.HasPrefix(n, "mod_") {
				p += ", " + meta.Style
			}
			fmt.Printf("%s\t%s\n", n, p)
		}
		return
	}
	for _, n := range names {
		src := filepath.Join(*dir, "raw", n+".png")
		w, h := 64, 64
		switch n {
		case "bg_space":
			w, h = 1440, 860
		case "title":
			w, h = 1440, 860
		}
		if err := convert(src, filepath.Join(*dir, n+".png"), w, h); err != nil {
			log.Printf("%s: %v", n, err)
		}
	}
}

func convert(src, dst string, w, h int) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return err
	}
	b := img.Bounds()
	// обрезка по пропорциям цели, по центру
	sw, sh := b.Dx(), b.Dy()
	if sw*h > sh*w {
		nw := sh * w / h
		b.Min.X += (sw - nw) / 2
		b.Max.X = b.Min.X + nw
	} else {
		nh := sw * h / w
		b.Min.Y += (sh - nh) / 2
		b.Max.Y = b.Min.Y + nh
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(out, out.Bounds(), img, b, draw.Src, nil)
	o, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer o.Close()
	return png.Encode(o, out)
}
