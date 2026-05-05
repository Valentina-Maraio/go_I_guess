package storage

import "go_i_guess/internal/task"

type Store interface {
	Load() ([]task.Task, error)
	Save(tasks []task.Task) error
}
