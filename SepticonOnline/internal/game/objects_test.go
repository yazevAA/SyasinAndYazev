package game

import (
	"testing"

	"septikon-online/internal/robot"
)

func TestNewGameInitializesCombatObjects(t *testing.T) {
	g, err := NewGame("game", "p1", "Player 1", "p2", "Player 2")
	if err != nil {
		t.Fatal(err)
	}

	if g.Satellites == nil || g.Shields == nil || g.Biodrones == nil {
		t.Fatal("списки игровых объектов должны быть инициализированы")
	}

	if len(g.Satellites) != 0 || len(g.Shields) != 0 || len(g.Biodrones) != 0 {
		t.Fatal("новая партия не должна содержать боевые объекты")
	}
}

func TestNewSatellite(t *testing.T) {
	position := robot.Position{Level: 4, Position: 8}

	satellite, err := NewSatellite("sat-1", "p1", position)
	if err != nil {
		t.Fatal(err)
	}

	if satellite.OwnerID != "p1" || satellite.Position != position || !satellite.Active {
		t.Fatal("сателлит создан с некорректными параметрами")
	}
}

func TestNewSatelliteRejectsInvalidPosition(t *testing.T) {
	_, err := NewSatellite(
		"sat-1",
		"p1",
		robot.Position{Level: 10, Position: 1},
	)

	if err == nil {
		t.Fatal("ожидалась ошибка для недопустимой позиции")
	}
}

func TestNewEnergyShield(t *testing.T) {
	position := robot.Position{Level: 7, Position: 12}

	shield, err := NewEnergyShield("shield-1", "p2", position)
	if err != nil {
		t.Fatal(err)
	}

	if shield.OwnerID != "p2" || shield.Position != position || !shield.Active {
		t.Fatal("энергощит создан с некорректными параметрами")
	}
}

func TestNewBiodroneStartsInCapsule(t *testing.T) {
	biodrone, err := NewBiodrone("bio-1", "p1")
	if err != nil {
		t.Fatal(err)
	}

	if biodrone.Status != BiodroneInCapsule {
		t.Fatalf(
			"ожидалось состояние %q, получено %q",
			BiodroneInCapsule,
			biodrone.Status,
		)
	}
}

func TestBiodroneAddWeapon(t *testing.T) {
	biodrone, err := NewBiodrone("bio-1", "p1")
	if err != nil {
		t.Fatal(err)
	}

	if err := biodrone.AddWeapon(robot.WeaponDrill); err != nil {
		t.Fatal(err)
	}

	if len(biodrone.Weapons) != 1 || biodrone.Weapons[0] != robot.WeaponDrill {
		t.Fatal("оружие не добавлено биодрону")
	}

	if err := biodrone.AddWeapon(robot.WeaponDrill); err != nil {
		t.Fatal("правила допускают несколько единиц одного типа оружия:", err)
	}

	if len(biodrone.Weapons) != 2 {
		t.Fatal("повторное вооружение не добавлено")
	}
}
