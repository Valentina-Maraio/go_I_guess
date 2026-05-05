package storage

import (
	"path/filepath"
	"testing"
	"time"

	"go_i_guess/internal/task"
)

func TestJSONStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tasks.json")
	store := NewJSONStore(path)

	due := time.Date(2026, time.May, 5, 0, 0, 0, 0, time.UTC)
	in := []task.Task{{
		ID:        1,
		Title:     "learn go",
		DueDate:   &due,
		Completed: false,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}}

	if err := store.Save(in); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	out, err := store.Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(out) != 1 {
		t.Fatalf("expected one task, got %d", len(out))
	}
	if out[0].Title != "learn go" {
		t.Fatalf("unexpected title: %s", out[0].Title)
	}
	if out[0].DueDate == nil || !out[0].DueDate.Equal(due) {
		t.Fatalf("due date mismatch")
	}
}
