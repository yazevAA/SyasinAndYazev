// Команда rubezh запускает игру «Урановый рубеж».
package main

import (
	"flag"
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"rubezh/internal/ui"
)

func main() {
	seed := flag.Uint64("seed", 0, "зерно случайности (0 = от времени)")
	shot := flag.String("screenshot", "", "сохранить кадр в PNG и выйти")
	scene := flag.String("scene", "", "тестовая сцена: menu, help, settings, lobby, setup, start, select, battle, activate, over")
	flag.Parse()
	ebiten.SetWindowTitle("Урановый рубеж")
	ebiten.SetWindowSize(ui.ScreenW, ui.ScreenH)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if err := ebiten.RunGame(ui.NewGame(ui.Config{Seed: seedOrTime(*seed), Screenshot: *shot, Scene: *scene})); err != nil {
		log.Fatal(err)
	}
}
