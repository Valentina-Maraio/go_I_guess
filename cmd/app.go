package cmd

import (
	"errors"
	"flag"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go_i_guess/internal/storage"
	"go_i_guess/internal/task"
)

type App struct {
	store   storage.Store
	manager *task.Manager
}

func NewApp(store storage.Store) (*App, error) {
	tasks, err := store.Load()
	if err != nil {
		return nil, err
	}
	return &App{store: store, manager: task.NewManager(tasks)}, nil
}

func (a *App) Run(args []string) (string, error) {
	if len(args) == 0 {
		return usage(), nil
	}

	switch args[0] {
	case "add":
		return a.runAdd(args[1:])
	case "list":
		return a.runList(args[1:])
	case "edit":
		return a.runEdit(args[1:])
	case "done":
		return a.runDone(args[1:])
	case "delete":
		return a.runDelete(args[1:])
	case "help":
		return usage(), nil
	default:
		return "", fmt.Errorf("unknown command %q\n\n%s", args[0], usage())
	}
}

func (a *App) runAdd(args []string) (string, error) {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	title := fs.String("title", "", "task title")
	desc := fs.String("desc", "", "task description")
	due := fs.String("due", "", "optional due date in YYYY-MM-DD format")
	fs.SetOutput(new(strings.Builder))

	if err := fs.Parse(args); err != nil {
		return "", err
	}

	parsedDue, err := parseDueDate(*due)
	if err != nil {
		return "", err
	}

	created, err := a.manager.AddTask(*title, *desc, parsedDue)
	if err != nil {
		return "", err
	}
	if err := a.store.Save(a.manager.Snapshot()); err != nil {
		return "", err
	}

	return fmt.Sprintf("added task %d: %s", created.ID, created.Title), nil
}

func (a *App) runList(args []string) (string, error) {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	filter := fs.String("filter", "all", "all, done, todo")
	fs.SetOutput(new(strings.Builder))
	if err := fs.Parse(args); err != nil {
		return "", err
	}

	tasks, err := a.manager.ListTasks(*filter)
	if err != nil {
		return "", err
	}
	if len(tasks) == 0 {
		return "no tasks found", nil
	}

	var out strings.Builder
	for _, t := range tasks {
		status := "todo"
		if t.Completed {
			status = "done"
		}
		line := fmt.Sprintf("[%d] (%s) %s", t.ID, status, t.Title)
		if t.DueDate != nil {
			line += " due:" + t.DueDate.Format("2006-01-02")
		}
		if t.Description != "" {
			line += " - " + t.Description
		}
		out.WriteString(line)
		out.WriteByte('\n')
	}
	return strings.TrimRight(out.String(), "\n"), nil
}

func (a *App) runEdit(args []string) (string, error) {
	id, err := parseID(args)
	if err != nil {
		return "", err
	}

	fs := flag.NewFlagSet("edit", flag.ContinueOnError)
	fs.SetOutput(new(strings.Builder))

	title := ""
	titleSet := false
	fs.Func("title", "new task title", func(value string) error {
		title = value
		titleSet = true
		return nil
	})

	replaceDesc := ""
	replaceDescSet := false
	fs.Func("desc", "replace task description (empty string clears it)", func(value string) error {
		replaceDesc = value
		replaceDescSet = true
		return nil
	})

	appendDesc := ""
	appendDescSet := false
	fs.Func("append-desc", "append text to task description", func(value string) error {
		appendDesc = value
		appendDescSet = true
		return nil
	})

	removeText := ""
	removeTextSet := false
	fs.Func("remove-text", "remove substring from task description", func(value string) error {
		removeText = value
		removeTextSet = true
		return nil
	})

	if err := fs.Parse(args[1:]); err != nil {
		return "", err
	}
	if len(fs.Args()) > 0 {
		return "", fmt.Errorf("unexpected argument %q", fs.Args()[0])
	}

	descOps := 0
	if replaceDescSet {
		descOps++
	}
	if appendDescSet {
		descOps++
	}
	if removeTextSet {
		descOps++
	}
	if descOps > 1 {
		return "", errors.New("use only one description operation: -desc, -append-desc, or -remove-text")
	}
	if !titleSet && descOps == 0 {
		return "", errors.New("no changes requested; use -title, -desc, -append-desc, or -remove-text")
	}

	if titleSet {
		if err := a.manager.UpdateTitle(id, title); err != nil {
			if errors.Is(err, task.ErrTaskNotFound) {
				return "", fmt.Errorf("task %d not found", id)
			}
			return "", err
		}
	}

	if replaceDescSet {
		if err := a.manager.ReplaceDescription(id, replaceDesc); err != nil {
			if errors.Is(err, task.ErrTaskNotFound) {
				return "", fmt.Errorf("task %d not found", id)
			}
			return "", err
		}
	}

	if appendDescSet {
		if err := a.manager.AppendDescription(id, appendDesc); err != nil {
			if errors.Is(err, task.ErrTaskNotFound) {
				return "", fmt.Errorf("task %d not found", id)
			}
			return "", err
		}
	}

	if removeTextSet {
		removed, err := a.manager.RemoveTextFromDescription(id, removeText)
		if err != nil {
			if errors.Is(err, task.ErrTaskNotFound) {
				return "", fmt.Errorf("task %d not found", id)
			}
			return "", err
		}
		if !removed {
			return fmt.Sprintf("task %d unchanged: text not found in description", id), nil
		}
	}

	if err := a.store.Save(a.manager.Snapshot()); err != nil {
		return "", err
	}
	return fmt.Sprintf("updated task %d", id), nil
}

func (a *App) runDone(args []string) (string, error) {
	id, err := parseID(args)
	if err != nil {
		return "", err
	}
	if err := a.manager.MarkDone(id); err != nil {
		if errors.Is(err, task.ErrTaskNotFound) {
			return "", fmt.Errorf("task %d not found", id)
		}
		return "", err
	}
	if err := a.store.Save(a.manager.Snapshot()); err != nil {
		return "", err
	}
	return fmt.Sprintf("marked task %d as done", id), nil
}

func (a *App) runDelete(args []string) (string, error) {
	id, err := parseID(args)
	if err != nil {
		return "", err
	}
	if err := a.manager.Delete(id); err != nil {
		if errors.Is(err, task.ErrTaskNotFound) {
			return "", fmt.Errorf("task %d not found", id)
		}
		return "", err
	}
	if err := a.store.Save(a.manager.Snapshot()); err != nil {
		return "", err
	}
	return fmt.Sprintf("deleted task %d", id), nil
}

func parseDueDate(in string) (*time.Time, error) {
	in = strings.TrimSpace(in)
	if in == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", in)
	if err != nil {
		return nil, fmt.Errorf("invalid due date %q, expected YYYY-MM-DD", in)
	}
	t = t.UTC()
	return &t, nil
}

func parseID(args []string) (int, error) {
	if len(args) == 0 {
		return 0, errors.New("missing task id")
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		return 0, fmt.Errorf("invalid task id %q", args[0])
	}
	if id <= 0 {
		return 0, errors.New("task id must be positive")
	}
	return id, nil
}

func usage() string {
	return strings.Join([]string{
		"usage:",
		"  task add -title \"Read Go docs\" [-desc \"...\"] [-due 2026-05-10]",
		"  task list [-filter all|done|todo]",
		"  task edit <id> [-title \"...\"] [-desc \"...\"] [-append-desc \"...\"] [-remove-text \"...\"]",
		"  task done <id>",
		"  task delete <id>",
		"  task help",
	}, "\n")
}
