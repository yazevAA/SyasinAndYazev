package ui

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"rubezh/internal/ai"
	e "rubezh/internal/engine"
)

func (g *Game) menuButtons() {
	items := []struct {
		label string
		f     func()
	}{
		{"Играть против бота (за синих)", func() { g.leaveNet(); g.startMatch(true) }},
		{"Играть вдвоём за одним компьютером", func() { g.leaveNet(); g.startMatch(false) }},
		{"Игра по сети", func() { g.openLobby() }},
		{"Правила", func() { g.mode = modeHelp }},
		{"Настройки", func() { g.mode = modeSettings }},
		{"Выход", func() { quitRequested = true }},
	}
	if g.st != nil && g.st.Phase != e.PhOver {
		items = append([]struct {
			label string
			f     func()
		}{{"Продолжить партию", func() { g.mode = modePlay }}}, items...)
	}
	for i, it := range items {
		y := 430 + i*52
		g.buttons = append(g.buttons, button{rect: image.Rect(ScreenW/2-220, y, ScreenW/2+220, y+42), label: it.label, onClick: it.f})
	}
}

func (g *Game) subButtons() {
	add := func(label string, f func(), active bool) {
		y := 300 + 52*len(g.buttons)
		g.buttons = append(g.buttons, button{rect: image.Rect(ScreenW/2-260, y, ScreenW/2+260, y+42), label: label, onClick: f, active: active})
	}
	if g.mode == modeSettings {
		bw := "Победа новичка (15 повреждений): выкл"
		if g.opts.BeginnerWin {
			bw = "Победа новичка (15 повреждений): вкл"
		}
		add(bw, func() { g.opts.BeginnerWin = !g.opts.BeginnerWin }, g.opts.BeginnerWin)
		lull := "Лимит затишья: выкл"
		if g.opts.LullLimit > 0 {
			lull = "Лимит затишья: " + itoa(g.opts.LullLimit) + " ходов"
		}
		add(lull, func() {
			switch g.opts.LullLimit {
			case 0:
				g.opts.LullLimit = 40
			case 40:
				g.opts.LullLimit = 80
			default:
				g.opts.LullLimit = 0
			}
		}, false)
		lvl := "Бот: обычный"
		if g.level == ai.Easy {
			lvl = "Бот: лёгкий"
		}
		add(lvl, func() {
			if g.level == ai.Easy {
				g.level = ai.Normal
			} else {
				g.level = ai.Easy
			}
		}, false)
	}
	g.buttons = append(g.buttons, button{rect: image.Rect(ScreenW/2-120, ScreenH-80, ScreenW/2+120, ScreenH-38), label: "Назад", onClick: func() { g.mode = modeMenu }})
}

func (g *Game) drawMenu(dst *ebiten.Image) {
	if t := icon("title"); t != nil {
		op := &ebiten.DrawImageOptions{}
		op.ColorScale.Scale(0.55, 0.55, 0.55, 1)
		dst.DrawImage(t, op)
	}
	fillRect(dst, ScreenW/2-300, 230, 600, 480, color.RGBA{8, 11, 24, 200})
	drawTextCentered(dst, "УРАНОВЫЙ РУБЕЖ", ft.huge, ScreenW/2, 260, colAccent)
	drawTextCentered(dst, "Две станции, один астероидный пояс и весь уран, который успеете забрать", ft.normal, ScreenW/2, 330, colText)
	drawTextCentered(dst, "Esc: меню во время партии", ft.small, ScreenW/2, 370, colDim)
}

func (g *Game) drawSettings(dst *ebiten.Image) {
	g.drawBackground(dst)
	drawTextCentered(dst, "Настройки", ft.huge, ScreenW/2, 180, colAccent)
	drawTextCentered(dst, "Изменения действуют с новой партии.", ft.normal, ScreenW/2, 250, colDim)
}

const helpText = `Цель. Лишить противника возможности наносить урон вашей станции. Кто больше не может навредить, проигрывает; если не может никто, ничья.

Ход. Бросается один кубик. Вы обязаны пройти одним клоном (или своим шпионом) ровно столько клеток, не разворачиваясь назад. Отсек, где клон остановился, срабатывает: производство обязательно, боевые отсеки и ремонт по желанию. Затем ваши биодроны на станции врага могут пройти столько же клеток, ракеты и капсулы пролетают это число клеток, а в конце хода стреляют сателлиты и ручное оружие.

Станция. Внизу два ряда производства, в середине склады и шахта с оружейной и шлюзами, наверху два ряда боевых отсеков и поверхность. На поверхность выходят через крайние клетки. Клоны на поверхности становятся наводчиками: боевые отсеки бьют по линии каждого выбранного наводчика, за каждого платится цена отсека.

Склады. Ресурс берётся из ячейки у входа (у шахты), кладётся в самую дальнюю пустую. Если повреждение отрезает вход от всех ресурсов, склад закрывается. Новый клон появляется на свободном шлюзе, когда кислорода на складе становится больше, чем ваших клонов.

Оружие. Лазер бьёт первый вражеский объект на линии или первый целый отсек. Ракеты летят по кубику и бьют в первый отсек станции; ядерная бьёт крестом. Капсула высаживает биодрона, который ходит по станции врага. Щиты гасят ракеты, капсулы и лучи. Сателлит сбивает всё вражеское в радиусе 3. Термитная мина бьёт уровень, равный кубику. Шпионаж вербует вражеского клона на линии, перехват забирает сателлит.

Оружейная. Пока ваш клон стоит на буре, вибропушке или взрывчатке в шахте, это оружие есть у всех ваших клонов и биодронов. Бур бьёт соседние клетки, вибропушка ровно через одну, взрывчатка позволяет подорвать клетку, с которой уходите.

Управление. Клик по своей фигуре показывает, куда она может сходить. Клик по подсвеченной клетке делает ход. При активации отметьте наводчиков на поверхности и нажмите «Применить». Наведите курсор на клетку, чтобы прочитать, что в ней.`

func (g *Game) drawHelp(dst *ebiten.Image) {
	g.drawBackground(dst)
	fillRect(dst, 120, 40, ScreenW-240, ScreenH-140, color.RGBA{8, 11, 24, 220})
	drawTextCentered(dst, "Правила", ft.big, ScreenW/2, 52, colAccent)
	y := 90.0
	for _, line := range wrap(helpText, ft.normal, ScreenW-300) {
		drawText(dst, line, ft.normal, 150, y, colText)
		y += 20
	}
}
