package client

import (
	"path/filepath"
	"testing"
)

func TestDefaultServerIsUsersServer(t *testing.T) {
	s, err := LoadSettings(filepath.Join(t.TempDir(), "нет.json"))
	if err != nil || s.Server != "170.168.13.61:8095" {
		t.Fatalf("сервер по умолчанию: %q %v", s.Server, err)
	}
	if New(s.Server).Addr != "170.168.13.61:8095" {
		t.Fatal("адрес клиента")
	}
}
