package utils

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/cmille62/psc-cli/types"
)

func TestJSONFormatter_Extension(t *testing.T) {
	j := JSONFormatter{}
	want := "json"
	if ext := j.Extension(); ext != want {
		t.Errorf("Extension() = %q; want %q", ext, want)
	}
}

func TestJSONFormatter_Format(t *testing.T) {
	j := JSONFormatter{}

	data := []types.PSCResponse{
		{PscCode: "R418", PscType: "Type1", PscCodeLongName: "Sample description"},
		{PscCode: "A123", PscType: "Type2", PscCodeLongName: "Another desc"},
	}

	got, err := j.Format(data)
	if err != nil {
		t.Fatalf("Format() error = %v", err)
	}

	// Unmarshal back to check valid json and content equality
	var unmarshaled []types.PSCResponse
	if err := json.Unmarshal(got, &unmarshaled); err != nil {
		t.Fatalf("Format() produced invalid JSON: %v", err)
	}

	if len(unmarshaled) != len(data) {
		t.Errorf("Format() result length = %d; want %d", len(unmarshaled), len(data))
	}
}

func TestJSONFormatter_Save(t *testing.T) {
	j := JSONFormatter{}

	data := []types.PSCResponse{
		{PscCode: "R418", PscType: "Type1", PscCodeLongName: "Sample description"},
	}

	filename := "dist/testfile.json"

	err := j.Save(data, filename)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	info, err := os.Stat(filename)
	if err != nil {
		t.Fatalf("Expected file %s to exist, but got error: %v", filename, err)
	}
	if info.IsDir() {
		t.Fatalf("Expected %s to be a file, but it is a directory", filename)
	}

	content, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("Failed to read saved file: %v", err)
	}

	var loaded []types.PSCResponse
	if err := json.Unmarshal(content, &loaded); err != nil {
		t.Fatalf("Saved file contains invalid JSON: %v", err)
	}

	if len(loaded) != len(data) || loaded[0].PscCode != data[0].PscCode || loaded[0].PscCodeLongName != data[0].PscCodeLongName {
		t.Errorf("Saved data mismatch. Got %+v, want %+v", loaded, data)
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
}
