package utils

import (
	"fmt"
	"os"

	"github.com/cmille62/psc-cli/types"
	"gopkg.in/yaml.v3"
)

type YAMLFormatter struct{}

func (y YAMLFormatter) Extension() string {
	return "yaml"
}

func (y YAMLFormatter) Format(data []types.PSCResponse) ([]byte, error) {
	return yaml.Marshal(data)
}

func (y YAMLFormatter) Save(data []types.PSCResponse, abs_path string) error {
	var distDir = RootDir(abs_path)

	if err := os.MkdirAll(distDir, 0755); err != nil {
		return fmt.Errorf("failed to create dist directory: %w", err)
	}

	content, err := y.Format(data)
	if err != nil {
		return err
	}

	return os.WriteFile(abs_path, content, 0644)
}
