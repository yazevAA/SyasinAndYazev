package engine

import "testing"

// Мелочи финального ревью.

func TestPairWinnerSurvivesHitFromPairLoser(t *testing.T) {
	s := blank()
	s.Active = SideA
	addClone(s, SideA, 5, 10) // бур у A: биодроны A бьют на 1
	addClone(s, SideB, 5, 10) // бур у B
	addClone(s, SideB, 4, 10) // вибропушка у B
	b1 := addBio(s, SideA, 1, 5)
	c1 := addClone(s, SideB, 1, 6) // взаимная пара с b1, побеждает активный A
	c2 := addClone(s, SideB, 1, 3) // достаёт b1 вибропушкой в одну сторону
	b2 := addBio(s, SideA, 2, 2)   // взаимная пара с c2, побеждает A
	s.resolveZones()
	alive := func(id int) bool { _, ok := pieceByID(s, id); return ok }
	if !alive(b1) || !alive(b2) || alive(c1) || alive(c2) {
		t.Fatalf("b1 %v b2 %v c1 %v c2 %v", alive(b1), alive(b2), alive(c1), alive(c2))
	}
}

func TestPodBackupSkipsOccupiedWithoutKilling(t *testing.T) {
	s := blank()
	s.Turn = 5
	s.addPiece(Piece{Kind: Bio, Color: SideA, Ctrl: SideA, Pos: lineCell(SideB, 7, 10)})
	c := s.addPiece(Piece{Kind: Clone, Color: SideB, Ctrl: SideB, Pos: lineCell(SideB, 8, 10)})
	addObj(s, ObjPod, SideA, Pos{21, 10})
	setDie(s, 3)
	s.flyAll(SideA)
	if _, ok := pieceByID(s, c); !ok {
		t.Fatal("клон на промежуточной клетке не должен гибнуть")
	}
	i, ok := s.PieceAt(lineCell(SideB, 9, 10))
	if !ok || s.Pieces[i].Kind != Bio || len(s.Objs) != 0 {
		t.Fatalf("биодрон садится на ближайшую свободную клетку (поверхность): %+v %+v", s.Pieces, s.Objs)
	}
}

func TestSensorOffersEveryBioWhenNoRoom(t *testing.T) {
	s := blank()
	for w := 0; w < 8; w++ {
		fill(s, SideA, w, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9)
	}
	for i := 0; i < 12; i++ {
		addClone(s, SideA, 2, i)
	}
	b1 := addBio(s, SideB, 7, 4)
	b2 := addBio(s, SideB, 8, 12)
	atModule(t, s, SideA, SensorCabin)
	s.Phase = PhActivate
	got := map[int]bool{}
	for _, a := range s.LegalActions() {
		got[a.Target] = true
	}
	if !got[b1] || !got[b2] {
		t.Fatalf("рубка должна предлагать обоих биодронов: %v", got)
	}
}
