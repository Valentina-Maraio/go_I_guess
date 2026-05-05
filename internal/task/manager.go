package task

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

var ErrTaskNotFound = errors.New("task not found")

type Task struct {
	ID          int        `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description,omitempty"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	Completed   bool       `json:"completed"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type Manager struct {
	tasks  []Task
	nextID int
}

func NewManager(existing []Task) *Manager {
	copied := make([]Task, len(existing))
	copy(copied, existing)

	maxID := 0
	for _, t := range copied {
		if t.ID > maxID {
			maxID = t.ID
		}
	}

	return &Manager{tasks: copied, nextID: maxID + 1}
}

func (m *Manager) AddTask(title, description string, dueDate *time.Time) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, errors.New("title must not be empty")
	}

	now := time.Now().UTC()
	task := Task{
		ID:          m.nextID,
		Title:       title,
		Description: strings.TrimSpace(description),
		DueDate:     cloneTime(dueDate),
		Completed:   false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	m.tasks = append(m.tasks, task)
	m.nextID++
	return task, nil
}

func (m *Manager) ListTasks(filter string) ([]Task, error) {
	filter = strings.ToLower(strings.TrimSpace(filter))
	if filter == "" {
		filter = "all"
	}
	if filter != "all" && filter != "done" && filter != "todo" {
		return nil, fmt.Errorf("invalid filter %q, expected all, done, or todo", filter)
	}

	result := make([]Task, 0, len(m.tasks))
	for _, t := range m.tasks {
		switch filter {
		case "all":
			result = append(result, cloneTask(t))
		case "done":
			if t.Completed {
				result = append(result, cloneTask(t))
			}
		case "todo":
			if !t.Completed {
				result = append(result, cloneTask(t))
			}
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})
	return result, nil
}

func (m *Manager) MarkDone(id int) error {
	for i := range m.tasks {
		if m.tasks[i].ID == id {
			if !m.tasks[i].Completed {
				m.tasks[i].Completed = true
				m.tasks[i].UpdatedAt = time.Now().UTC()
			}
			return nil
		}
	}
	return ErrTaskNotFound
}

func (m *Manager) Delete(id int) error {
	for i := range m.tasks {
		if m.tasks[i].ID == id {
			m.tasks = append(m.tasks[:i], m.tasks[i+1:]...)
			return nil
		}
	}
	return ErrTaskNotFound
}

func (m *Manager) UpdateTitle(id int, title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return errors.New("title must not be empty")
	}

	t, err := m.findTaskByID(id)
	if err != nil {
		return err
	}

	if t.Title == title {
		return nil
	}
	t.Title = title
	t.UpdatedAt = time.Now().UTC()
	return nil
}

func (m *Manager) ReplaceDescription(id int, description string) error {
	t, err := m.findTaskByID(id)
	if err != nil {
		return err
	}

	description = strings.TrimSpace(description)
	if t.Description == description {
		return nil
	}
	t.Description = description
	t.UpdatedAt = time.Now().UTC()
	return nil
}

func (m *Manager) AppendDescription(id int, text string) error {
	if strings.TrimSpace(text) == "" {
		return errors.New("append text must not be empty")
	}

	t, err := m.findTaskByID(id)
	if err != nil {
		return err
	}

	if t.Description == "" {
		t.Description = text
	} else {
		t.Description += text
	}
	t.UpdatedAt = time.Now().UTC()
	return nil
}

func (m *Manager) RemoveTextFromDescription(id int, substring string) (bool, error) {
	if strings.TrimSpace(substring) == "" {
		return false, errors.New("remove text must not be empty")
	}

	t, err := m.findTaskByID(id)
	if err != nil {
		return false, err
	}

	updated := strings.ReplaceAll(t.Description, substring, "")
	if updated == t.Description {
		return false, nil
	}
	t.Description = updated
	t.UpdatedAt = time.Now().UTC()
	return true, nil
}

func (m *Manager) Snapshot() []Task {
	out := make([]Task, len(m.tasks))
	for i := range m.tasks {
		out[i] = cloneTask(m.tasks[i])
	}
	return out
}

func (m *Manager) findTaskByID(id int) (*Task, error) {
	for i := range m.tasks {
		if m.tasks[i].ID == id {
			return &m.tasks[i], nil
		}
	}
	return nil, ErrTaskNotFound
}

func cloneTask(t Task) Task {
	return Task{
		ID:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		DueDate:     cloneTime(t.DueDate),
		Completed:   t.Completed,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}

func cloneTime(in *time.Time) *time.Time {
	if in == nil {
		return nil
	}
	copied := *in
	return &copied
}
