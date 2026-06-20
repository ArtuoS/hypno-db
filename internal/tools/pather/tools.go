package pather

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var ErrPageNotFound = errors.New("page not found")

func TableExists(location string) error {
	info, err := os.Stat(location)
	if err == nil {
		if info.IsDir() {
			return nil
		}

		return errors.New("not a table")
	}

	if errors.Is(err, os.ErrNotExist) {
		return errors.New("table does not exist")
	}

	return fmt.Errorf("internal server error: %w", err)
}

func GetPage(location string, destination any) error {
	fd, err := os.ReadFile(location + ".json")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrPageNotFound
		}
		return err
	}

	if err := json.Unmarshal(fd, destination); err != nil {
		return fmt.Errorf("failed to unmarshal %s.json: %w", location, err)
	}

	return nil
}

func SavePage(location string, data any) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	dir := filepath.Dir(location + ".json")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	if err := os.WriteFile(location+".json", jsonData, 0o644); err != nil {
		return fmt.Errorf("failed to write %s.json: %w", location, err)
	}

	return nil
}
