package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func Save(dir, name string, v any) error {
	path := filepath.Join(dir, name)
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("storage save %s: %w", name, err)
	}

	f, err := os.Create(path)
	if err != nil {
		// create directory if needed
		if os.IsNotExist(err) {
			if mkerr := os.MkdirAll(dir, 0755); mkerr != nil {
				return fmt.Errorf("storage save %s: %w", name, mkerr)
			}
			f, err = os.Create(path)
		}
		if err != nil {
			return fmt.Errorf("storage save %s: %w", name, err)
		}
	}
	defer f.Close()

	_, err = f.Write(data)
	if err != nil {
		return fmt.Errorf("storage save %s: %w", name, err)
	}

	return nil
}

func Load(dir, name string, v any) error {
	path := filepath.Join(dir, name)
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("storage load %s: %w", name, err)
	}

	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("storage load %s: %w", name, err)
	}

	return nil
}

func Exists(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

func Delete(dir, name string) error {
	path := filepath.Join(dir, name)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("storage delete %s: %w", name, err)
	}
	return nil
}

func Dir(repoPath string) string {
	return filepath.Join(repoPath, ".git", "autopick")
}
