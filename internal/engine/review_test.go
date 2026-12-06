package engine

import "testing"

// Находки финального ревью.

func TestFAQ9FilterOnPartlyBlockedOxygen(t *testing.T) {
	s := blank()
	fill(s, SideA, whOxygen, 1, 2, 4, 5, 6, 7, 8, 9)
	l, c := WhCell(whOxygen, 3)
	dmg(s, SideA, l, c)
	for i := 0; i < 12; i++ {
		addClone(s, SideA, 1, i)
	}
	s.produce(SideA, AirFilter)
	if s.Count(SideA, Oxygen, false) != 9 || s.Count(SideA, Oxygen, true) != 3 {
		t.Fatalf("FAQ 9: 2 потрачено, 3 произведено; всего %d, доступно %d", s.Count(SideA, Oxygen, false), s.Count(SideA, Oxygen, true))
	}
}

func TestSpyCanRepairEnemyToReachExplosive(t *testing.T) {
	s := blank()
	addSpy(s, SideB, 1, 8)
	dmg(s, SideB, 2, 10) // нижний шлюз B: выход из L1/L2 в шахту закрыт
	fillN(s, SideB, Energy, 2)
	if !s.CanEverDamage(SideA) {
		t.Fatal("шпион починит шлюз сварочным ремонтом B и дойдёт до взрывчатки")
	}
}

func TestSpyAlreadyArmedCanDamage(t *testing.T) {
	s := blank()
	addSpy(s, SideB, 1, 8)
	dmg(s, SideB, 2, 10)
	addClone(s, SideB, 3, 10) // клон B на взрывчатке: шпион вооружён
	if !s.CanEverDamage(SideA) {
		t.Fatal("вооружённый взрывчаткой шпион может подорвать клетку следующим ходом")
	}
}

func TestSpyTheftFeedsEconomy(t *testing.T) {
	s := blank()
	addClone(s, SideA, 8, 3)
	addClone(s, SideA, 9, 4)
	l, c := WhCell(whBiomass, 0)
	dmg(s, SideA, l, c) // своя экономика мертва: биомассу класть некуда, ресурсов нет
	if s.CanEverDamage(SideA) {
		t.Fatal("подготовка: без кражи урона быть не должно")
	}
	addSpy(s, SideB, 5, 10) // шпион A в шахте B у склада ракет
	fillN(s, SideB, Rocket, 3)
	dmg(s, SideB, 3, 10) // взрывчатка B разрушена
	if !s.CanEverDamage(SideA) {
		t.Fatal("шпион украдёт ракету, её можно запустить")
	}
}
