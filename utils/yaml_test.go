package utils

import (
	"os"
	"testing"

	"github.com/cmille62/psc-cli/types"
)

func TestYAMLFormatter_Extension(t *testing.T) {
	y := YAMLFormatter{}
	want := "yaml"
	if got := y.Extension(); got != want {
		t.Errorf("Extension() = %q; want %q", got, want)
	}
}

func TestYAMLFormatter_Format(t *testing.T) {
	y := YAMLFormatter{}

	data := []types.PSCResponse{
		{PscCode: "R418", PscType: "Type1", PscCodeLongName: "Sample description"},
		{PscCode: "A123", PscType: "Type2", PscCodeLongName: "Another desc"},
	}

	out, err := y.Format(data)
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}

	wantSubstring := "- psc_code: R418"
	if !contains(string(out), wantSubstring) {
		t.Errorf("Format() output does not contain expected substring %q", wantSubstring)
	}
}

func contains(s, substr string) bool {
	return len(substr) == 0 || (len(substr) <= len(s) && (indexOf(s, substr) >= 0))
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func TestYAMLFormatter_Save(t *testing.T) {
	y := YAMLFormatter{}

	data := []types.PSCResponse{
		{PscCode: "R418", PscType: "Type1", PscCodeLongName: "Sample description"},
	}

	filename := "dist/test_output.yaml"

	err := y.Save(data, filename)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	defer func() {
		if removeFileErr := os.Remove(filename); removeFileErr != nil {
			t.Errorf("Failed to remove test file %q: %v", filename, removeFileErr)
		} else {
			dir := "dist"
			if removeDirErr := os.Remove(dir); removeDirErr != nil {
				t.Logf("Failed to remove directory %q: %v", dir, removeDirErr)
			}
		}
	}()

	info, err := os.Stat(filename)
	if err != nil {
		t.Fatalf("Expected file %q to be created, but got error: %v", filename, err)
	}

	if info.IsDir() {
		t.Fatalf("Expected file %q but found a directory", filename)
	}

	content, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("Failed to read written file: %v", err)
	}

	formatted, err := y.Format(data)
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}

	if string(content) != string(formatted) {
		t.Errorf("Saved file content does not match formatted output")
	}
}
