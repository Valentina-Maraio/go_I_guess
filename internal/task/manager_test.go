package task

import (
	"testing"
	"time"
)

func TestAddTaskAndListFilter(t *testing.T) {
	m := NewManager(nil)
	due := time.Date(2026, time.May, 4, 0, 0, 0, 0, time.UTC)

	first, err := m.AddTask("learn go", "read chapter 1", &due)
	if err != nil {
		t.Fatalf("AddTask returned error: %v", err)
	}
	_, err = m.AddTask("practice", "", nil)
	if err != nil {
		t.Fatalf("AddTask returned error: %v", err)
	}

	if first.ID != 1 {
		t.Fatalf("expected first id to be 1, got %d", first.ID)
	}
	if first.DueDate == nil || !first.DueDate.Equal(due) {
		t.Fatalf("due date mismatch")
	}

	if err := m.MarkDone(1); err != nil {
		t.Fatalf("MarkDone returned error: %v", err)
	}

	done, err := m.ListTasks("done")
	if err != nil {
		t.Fatalf("ListTasks(done) returned error: %v", err)
	}
	if len(done) != 1 || done[0].ID != 1 {
		t.Fatalf("expected one done task with id 1")
	}

	todo, err := m.ListTasks("todo")
	if err != nil {
		t.Fatalf("ListTasks(todo) returned error: %v", err)
	}
	if len(todo) != 1 || todo[0].ID != 2 {
		t.Fatalf("expected one todo task with id 2")
	}
}

func TestDeleteAndNotFoundErrors(t *testing.T) {
	m := NewManager(nil)
	_, _ = m.AddTask("a", "", nil)

	if err := m.Delete(999); err != ErrTaskNotFound {
		t.Fatalf("expected ErrTaskNotFound for missing delete, got %v", err)
	}
	if err := m.MarkDone(999); err != ErrTaskNotFound {
		t.Fatalf("expected ErrTaskNotFound for missing mark done, got %v", err)
	}

	if err := m.Delete(1); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}
	all, err := m.ListTasks("all")
	if err != nil {
		t.Fatalf("ListTasks(all) returned error: %v", err)
	}
	if len(all) != 0 {
		t.Fatalf("expected all tasks deleted")
	}
}

func TestEditOperations(t *testing.T) {
	m := NewManager(nil)
	_, err := m.AddTask("learn go", "hello world", nil)
	if err != nil {
		t.Fatalf("AddTask returned error: %v", err)
	}

	if err := m.UpdateTitle(1, "learn go deeply"); err != nil {
		t.Fatalf("UpdateTitle returned error: %v", err)
	}
	if err := m.ReplaceDescription(1, "intro text"); err != nil {
		t.Fatalf("ReplaceDescription returned error: %v", err)
	}
	if err := m.AppendDescription(1, " and more"); err != nil {
		t.Fatalf("AppendDescription returned error: %v", err)
	}

	removed, err := m.RemoveTextFromDescription(1, "more")
	if err != nil {
		t.Fatalf("RemoveTextFromDescription returned error: %v", err)
	}
	if !removed {
		t.Fatalf("expected remove operation to change description")
	}

	tasks, err := m.ListTasks("all")
	if err != nil {
		t.Fatalf("ListTasks returned error: %v", err)
	}
	if got := tasks[0].Title; got != "learn go deeply" {
		t.Fatalf("unexpected title: %q", got)
	}
	if got := tasks[0].Description; got != "intro text and " {
		t.Fatalf("unexpected description after remove: %q", got)
	}

	if err := m.ReplaceDescription(1, ""); err != nil {
		t.Fatalf("ReplaceDescription clear returned error: %v", err)
	}

	tasks, err = m.ListTasks("all")
	if err != nil {
		t.Fatalf("ListTasks returned error: %v", err)
	}
	if tasks[0].Description != "" {
		t.Fatalf("expected cleared description, got %q", tasks[0].Description)
	}
}

func TestEditErrors(t *testing.T) {
	m := NewManager(nil)
	_, _ = m.AddTask("a", "desc", nil)

	if err := m.UpdateTitle(999, "x"); err != ErrTaskNotFound {
		t.Fatalf("expected ErrTaskNotFound for UpdateTitle, got %v", err)
	}
	if err := m.ReplaceDescription(999, "x"); err != ErrTaskNotFound {
		t.Fatalf("expected ErrTaskNotFound for ReplaceDescription, got %v", err)
	}
	if err := m.AppendDescription(999, "x"); err != ErrTaskNotFound {
		t.Fatalf("expected ErrTaskNotFound for AppendDescription, got %v", err)
	}
	if _, err := m.RemoveTextFromDescription(999, "x"); err != ErrTaskNotFound {
		t.Fatalf("expected ErrTaskNotFound for RemoveTextFromDescription, got %v", err)
	}

	if err := m.UpdateTitle(1, "   "); err == nil {
		t.Fatalf("expected error for empty title")
	}
	if err := m.AppendDescription(1, " "); err == nil {
		t.Fatalf("expected error for empty append text")
	}
	if _, err := m.RemoveTextFromDescription(1, " "); err == nil {
		t.Fatalf("expected error for empty remove text")
	}

	removed, err := m.RemoveTextFromDescription(1, "not-here")
	if err != nil {
		t.Fatalf("unexpected error removing missing text: %v", err)
	}
	if removed {
		t.Fatalf("expected no changes when substring is missing")
	}
}
