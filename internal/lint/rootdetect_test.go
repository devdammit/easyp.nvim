package lint

import (
	"os"
	"path/filepath"
	"testing"
)

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "easyp.yaml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestDetectRoot(t *testing.T) {
	dir := writeConfig(t, `
lint:
  use:
    - DEFAULT
generate:
  inputs:
    - directory:
        path: .
        root: proto
`)
	if got := DetectRoot(dir); got != "proto" {
		t.Errorf("got %q, want %q", got, "proto")
	}
}

func TestDetectRootNoGenerate(t *testing.T) {
	dir := writeConfig(t, "lint:\n  use:\n    - DEFAULT\n")
	if got := DetectRoot(dir); got != "" {
		t.Errorf("got %q, want empty", got)
	}
}

func TestDetectRootDotRoot(t *testing.T) {
	dir := writeConfig(t, `
generate:
  inputs:
    - directory:
        path: .
        root: .
`)
	if got := DetectRoot(dir); got != "" {
		t.Errorf("got %q, want empty", got)
	}
}

func TestDetectRootMissingConfig(t *testing.T) {
	if got := DetectRoot(t.TempDir()); got != "" {
		t.Errorf("got %q, want empty", got)
	}
}
