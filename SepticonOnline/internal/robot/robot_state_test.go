package robot

import "testing"

func TestConvertToSpyAndRestore(t *testing.T) {
	r := NewRobot("robot-1", "player-1", 3, 7)

	if err := r.ConvertToSpy("player-2"); err != nil {
		t.Fatal(err)
	}

	if !r.IsSpy ||
		r.OwnerID != "player-1" ||
		r.ControllerID != "player-2" ||
		r.OriginalOwnerID != "player-1" {
		t.Fatal("неверно сохранено состояние шпиона")
	}

	if err := r.RestoreFromSpy(); err != nil {
		t.Fatal(err)
	}

	if r.IsSpy ||
		r.OwnerID != "player-1" ||
		r.ControllerID != "player-1" ||
		r.OriginalOwnerID != "" {
		t.Fatal("неверно восстановлен первоначальный владелец")
	}
}

func TestConvertToSpyRejectsSameOwner(t *testing.T) {
	r := NewRobot("robot-1", "player-1", 3, 7)

	if err := r.ConvertToSpy("player-1"); err == nil {
		t.Fatal("ожидалась ошибка при попытке назначить прежнего владельца")
	}
}

func TestRobotAddWeapon(t *testing.T) {
	r := NewRobot("robot-1", "player-1", 3, 7)

	if err := r.AddWeapon(WeaponVibroCannon); err != nil {
		t.Fatal(err)
	}

	if len(r.Weapons) != 1 || r.Weapons[0] != WeaponVibroCannon {
		t.Fatal("оружие не добавлено роботу")
	}

	if err := r.AddWeapon(WeaponVibroCannon); err != nil {
		t.Fatal("правила допускают несколько единиц одного типа оружия:", err)
	}

	if len(r.Weapons) != 2 {
		t.Fatal("повторное вооружение не добавлено")
	}
}
