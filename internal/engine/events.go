package engine

import "fmt"

// EvKind это вид события для журнала и анимации.
type EvKind int

const (
	EvInfo EvKind = iota
	EvPlace
	EvRoll
	EvMove
	EvProduce
	EvNoEffect
	EvThaw
	EvDamage
	EvRepair
	EvKill
	EvLaser
	EvLaunch
	EvFly
	EvLand
	EvBoom
	EvShieldRestore
	EvSpy
	EvCapture
	EvSteal
	EvPlaceObj
	EvWin
)

// Event описывает одно событие партии.
type Event struct {
	Kind     EvKind
	Side     Side
	From, To Pos
	ObjKind  ObjKind
	Text     string
}

func ev(k EvKind, side Side, format string, a ...any) Event {
	return Event{Kind: k, Side: side, Text: fmt.Sprintf(format, a...)}
}

func evAt(k EvKind, side Side, from, to Pos, format string, a ...any) Event {
	return Event{Kind: k, Side: side, From: from, To: to, Text: fmt.Sprintf(format, a...)}
}
