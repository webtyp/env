package tests

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"webtyp.com/env"
)

func TestWriteAt_ReplacesOrAppendsAndLookupAtReadsIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("PORT=8080\nSERVER_SSH=old@host\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := env.WriteAt("SERVER_SSH", "deploy@app.example.com", path); err != nil {
		t.Fatal(err)
	}
	if err := env.WriteAt("FEATURE", "on", path); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if want := "PORT=8080\nSERVER_SSH=deploy@app.example.com\nFEATURE=on\n"; string(got) != want {
		t.Fatalf(".env = %q, want %q", got, want)
	}
	if v, ok := env.LookupAt("SERVER_SSH", path); !ok || v != "deploy@app.example.com" {
		t.Fatalf("LookupAt = %q, %v", v, ok)
	}
}

func TestWriteAt_CreatesTheFileAndRefusesTwoLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := env.WriteAt("SERVER_SSH", "deploy@host", path); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != "SERVER_SSH=deploy@host\n" {
		t.Fatalf(".env = %q", got)
	}
	if err := env.WriteAt("X", "a\nY=b", path); !errors.Is(err, env.ErrMultilineValue) {
		t.Fatalf("err = %v, want ErrMultilineValue", err)
	}
}
