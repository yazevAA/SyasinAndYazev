// Package config читает настройки из текстового файла вида KEY=VALUE и переменных окружения.
package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Load читает файл path (если он есть) и возвращает значения.
// Переменные окружения имеют приоритет над файлом. Пустые строки и строки с # пропускаются.
func Load(path string) (map[string]string, error) {
	out := map[string]string{}
	if path != "" {
		f, err := os.Open(path)
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		if err == nil {
			defer f.Close()
			sc := bufio.NewScanner(f)
			for n := 1; sc.Scan(); n++ {
				line := strings.TrimSpace(sc.Text())
				if line == "" || strings.HasPrefix(line, "#") {
					continue
				}
				k, v, ok := strings.Cut(line, "=")
				if !ok {
					return nil, fmt.Errorf("%s:%d: ожидалось КЛЮЧ=ЗНАЧЕНИЕ", path, n)
				}
				out[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), `"'`)
			}
			if err := sc.Err(); err != nil {
				return nil, err
			}
		}
	}
	for k := range out {
		if v, ok := os.LookupEnv(k); ok {
			out[k] = v
		}
	}
	return out, nil
}

// Get возвращает значение: окружение, затем файл, затем def.
func Get(cfg map[string]string, key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	if v, ok := cfg[key]; ok && v != "" {
		return v
	}
	return def
}
