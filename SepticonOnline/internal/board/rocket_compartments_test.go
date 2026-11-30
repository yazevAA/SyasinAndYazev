package board

import "testing"

func TestNewConfiguredBoardRocketCompartments(t *testing.T) {
	b, err := NewConfiguredBoard()
	if err != nil {
		t.Fatalf("не удалось создать игровое поле: %v", err)
	}

	rocketCompartments := []struct {
		level    int
		position int
	}{
		{level: 7, position: 5},
		{level: 7, position: 12},
		{level: 8, position: 11},
		{level: 8, position: 17},
	}

	for _, location := range rocketCompartments {
		compartment, err := b.FindCompartmentAt(
			location.level,
			location.position,
		)
		if err != nil {
			t.Fatalf(
				"не удалось найти отсек L%d-C%d: %v",
				location.level,
				location.position,
				err,
			)
		}

		if compartment.Type != CompartmentRocket {
			t.Errorf(
				"отсек L%d-C%d: ожидался тип rocket, получен %s",
				location.level,
				location.position,
				compartment.Type,
			)
		}
	}
}

func TestNewConfiguredBoardOtherCombatCompartments(t *testing.T) {
	b, err := NewConfiguredBoard()
	if err != nil {
		t.Fatalf("не удалось создать игровое поле: %v", err)
	}

	for level := 7; level <= 8; level++ {
		for position := 1; position <= CompartmentsPerLevel; position++ {
			isRocketCompartment :=
				(level == 7 && (position == 5 || position == 12)) ||
					(level == 8 && (position == 11 || position == 17))

			if isRocketCompartment {
				continue
			}

			compartment, err := b.FindCompartmentAt(level, position)
			if err != nil {
				t.Fatalf(
					"ошибка поиска отсека L%d-C%d: %v",
					level,
					position,
					err,
				)
			}

			if compartment.Type != CompartmentCombat {
				t.Errorf(
					"отсек L%d-C%d: ожидался тип combat, получен %s",
					level,
					position,
					compartment.Type,
				)
			}
		}
	}
}
