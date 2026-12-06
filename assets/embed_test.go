package assets

import (
	"testing"

	"rubezh/assets/meta"
)

func TestAllPromptedImagesPresent(t *testing.T) {
	for name := range meta.Prompts {
		img, ok := Icon(name)
		if !ok {
			t.Errorf("нет картинки %s", name)
			continue
		}
		want := 64
		if name == "bg_space" || name == "title" {
			want = 1440
		}
		if img.Bounds().Dx() != want {
			t.Errorf("%s: ширина %d", name, img.Bounds().Dx())
		}
	}
}

func TestMissingIconFallback(t *testing.T) {
	if _, ok := Icon("nope"); ok {
		t.Fatal("несуществующая картинка")
	}
}
