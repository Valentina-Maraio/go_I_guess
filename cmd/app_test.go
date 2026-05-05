package cmd

import (
	"path/filepath"
	"strings"
	"testing"

	"go_i_guess/internal/storage"
)

func TestAppRunHappyPath(t *testing.T) {
	dir := t.TempDir()
	store := storage.NewJSONStore(filepath.Join(dir, "tasks.json"))
	app, err := NewApp(store)
	if err != nil {
		t.Fatalf("NewApp returned error: %v", err)
	}

	out, err := app.Run([]string{"add", "-title", "write tests", "-desc", "start small"})
	if err != nil {
		t.Fatalf("add failed: %v", err)
	}
	if !strings.Contains(out, "added task 1") {
		t.Fatalf("unexpected add output: %s", out)
	}

	out, err = app.Run([]string{"done", "1"})
	if err != nil {
		t.Fatalf("done failed: %v", err)
	}
	if !strings.Contains(out, "marked task 1") {
		t.Fatalf("unexpected done output: %s", out)
	}

	out, err = app.Run([]string{"list", "-filter", "done"})
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if !strings.Contains(out, "(done)") {
		t.Fatalf("expected done task in list, got: %s", out)
	}
}

func TestAppEditCommand(t *testing.T) {
	dir := t.TempDir()
	store := storage.NewJSONStore(filepath.Join(dir, "tasks.json"))
	app, err := NewApp(store)
	if err != nil {
		t.Fatalf("NewApp returned error: %v", err)
	}

	_, err = app.Run([]string{"add", "-title", "learn go", "-desc", "basics"})
	if err != nil {
		t.Fatalf("add failed: %v", err)
	}

	out, err := app.Run([]string{"edit", "1", "-title", "learn go well", "-desc", "new text"})
	if err != nil {
		t.Fatalf("edit replace failed: %v", err)
	}
	if !strings.Contains(out, "updated task 1") {
		t.Fatalf("unexpected edit output: %s", out)
	}

	_, err = app.Run([]string{"edit", "1", "-append-desc", " plus"})
	if err != nil {
		t.Fatalf("edit append failed: %v", err)
	}

	_, err = app.Run([]string{"edit", "1", "-remove-text", "plus"})
	if err != nil {
		t.Fatalf("edit remove failed: %v", err)
	}

	_, err = app.Run([]string{"edit", "1", "-desc", ""})
	if err != nil {
		t.Fatalf("edit clear failed: %v", err)
	}

	listOut, err := app.Run([]string{"list", "-filter", "all"})
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if !strings.Contains(listOut, "learn go well") {
		t.Fatalf("expected updated title in list output, got: %s", listOut)
	}
	if strings.Contains(listOut, " - ") {
		t.Fatalf("expected cleared description, got: %s", listOut)
	}
}

func TestAppEditConflictValidation(t *testing.T) {
	dir := t.TempDir()
	store := storage.NewJSONStore(filepath.Join(dir, "tasks.json"))
	app, err := NewApp(store)
	if err != nil {
		t.Fatalf("NewApp returned error: %v", err)
	}

	_, err = app.Run([]string{"add", "-title", "learn go"})
	if err != nil {
		t.Fatalf("add failed: %v", err)
	}

	_, err = app.Run([]string{"edit", "1", "-desc", "a", "-append-desc", "b"})
	if err == nil {
		t.Fatalf("expected conflict error for multiple description operations")
	}
}
