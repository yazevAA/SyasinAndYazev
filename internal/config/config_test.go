package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFileAndEnv(t *testing.T) {
	p := filepath.Join(t.TempDir(), "server.env")
	os.WriteFile(p, []byte("# комментарий\nRUBEZH_ADDR=:9000\n\nDATABASE_URL=\"postgres://x\"\n"), 0o600)
	t.Setenv("RUBEZH_ADDR", ":7000")
	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if Get(cfg, "RUBEZH_ADDR", ":1") != ":7000" || Get(cfg, "DATABASE_URL", "") != "postgres://x" || Get(cfg, "NOPE", "d") != "d" {
		t.Fatalf("%v", cfg)
	}
	os.WriteFile(p, []byte("плохая строка\n"), 0o600)
	if _, err := Load(p); err == nil {
		t.Fatal("ожидалась ошибка формата")
	}
	if _, err := Load(filepath.Join(t.TempDir(), "нет")); err != nil {
		t.Fatal("отсутствующий файл не ошибка")
	}
}
