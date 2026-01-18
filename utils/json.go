package utils

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/cmille62/psc-cli/types"
)

type JSONFormatter struct{}

func (j JSONFormatter) Extension() string {
	return "json"
}

func (j JSONFormatter) Format(data []types.PSCResponse) ([]byte, error) {
	return json.MarshalIndent(data, "", "  ")
}

func (j JSONFormatter) Save(data []types.PSCResponse, abs_path string) error {
	var distDir = RootDir(abs_path)

	if err := os.MkdirAll(distDir, 0755); err != nil {
		return fmt.Errorf("failed to create dist directory: %w", err)
	}

	content, err := j.Format(data)
	if err != nil {
		return err
	}

	return os.WriteFile(abs_path, content, 0644)
}
