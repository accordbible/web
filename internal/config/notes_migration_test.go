package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateLegacyNotesDir(t *testing.T) {
	base := t.TempDir()
	legacy := filepath.Join(base, "notes")
	target := filepath.Join(base, "agentic-workspace", "notes")

	if err := os.MkdirAll(filepath.Join(legacy, "topics"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(target, ".gitkeep"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "43_3_16.md"), []byte("John 3:16 note"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "topics", "grace.md"), []byte("# Grace"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, ".drive-token.json"), []byte(`{"token":"secret"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, ".gitkeep"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	migrateLegacyNotesDir(legacy, target)

	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Fatalf("expected legacy dir removed after clean migration, stat err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "43_3_16.md")); err != nil {
		t.Fatalf("expected 43_3_16.md migrated: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "topics", "grace.md")); err != nil {
		t.Fatalf("expected topics/grace.md migrated: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, ".drive-token.json")); err != nil {
		t.Fatalf("expected .drive-token.json migrated: %v", err)
	}
}
