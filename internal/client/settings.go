package client

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// DefaultServer — адрес сервера по умолчанию.
const DefaultServer = "170.168.13.61:8095"

// Settings — локальные настройки сетевой игры (JSON-файл).
type Settings struct {
	Server string            `json:"server"`
	Name   string            `json:"name"`
	Tokens map[string]string `json:"tokens"` // "сервер|имя" → токен
}

// SettingsPath возвращает путь файла настроек в папке конфигурации пользователя.
func SettingsPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "rubezh", "settings.json")
}

// LoadSettings читает настройки; если файла нет, возвращает значения по умолчанию.
func LoadSettings(path string) (Settings, error) {
	s := Settings{Server: DefaultServer, Tokens: map[string]string{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return Settings{Server: DefaultServer, Tokens: map[string]string{}}, err
	}
	if s.Tokens == nil {
		s.Tokens = map[string]string{}
	}
	if s.Server == "" {
		s.Server = DefaultServer
	}
	return s, nil
}

// Save записывает настройки (токены доступны только владельцу файла).
func (s Settings) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// Token возвращает сохранённый токен игрока на сервере.
func (s Settings) Token(server, name string) string { return s.Tokens[server+"|"+name] }

// SetToken запоминает токен.
func (s *Settings) SetToken(server, name, token string) {
	if s.Tokens == nil {
		s.Tokens = map[string]string{}
	}
	s.Tokens[server+"|"+name] = token
}
