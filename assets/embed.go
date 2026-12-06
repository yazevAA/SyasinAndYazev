// Package assets встраивает картинки игры.
package assets

import (
	"bytes"
	"embed"
	"image"
	"image/png"
	"sync"
)

//go:embed *.png
var files embed.FS

var (
	mu    sync.Mutex
	cache = map[string]image.Image{}
)

// Icon возвращает встроенную картинку по имени без расширения.
func Icon(name string) (image.Image, bool) {
	mu.Lock()
	defer mu.Unlock()
	if img, ok := cache[name]; ok {
		return img, img != nil
	}
	data, err := files.ReadFile(name + ".png")
	if err != nil {
		cache[name] = nil
		return nil, false
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		cache[name] = nil
		return nil, false
	}
	cache[name] = img
	return img, true
}

// Background возвращает фон космоса.
func Background() (image.Image, bool) { return Icon("bg_space") }
