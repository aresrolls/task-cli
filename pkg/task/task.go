package task

import "time"

type Task struct {
	ID     int        `json:"id"`
	Desc   string     `json:"description"`
	Compl  bool       `json:"completed"`
	CrAt   time.Time  `json:"created_at"`
	ComAt  *time.Time `json:"completed_at,omitempty"`
	Parent int        `json:"parent,omitempty"`
}

// NewTask creates a new Task. The optional parent parameter can be used to
// set the Parent ID for subtasks. Example: NewTask(1, "desc") or
// NewTask(2, "sub", 1)
func NewTask(id int, desc string, parent ...int) *Task {
	p := 0
	if len(parent) > 0 {
		p = parent[0]
	}

	return &Task{
		ID:     id,
		Desc:   desc,
		Compl:  false,
		CrAt:   time.Now(),
		Parent: p,
	}
}

func (t *Task) Complete() {
	if !t.Compl {
		now := time.Now()
		t.Compl = true
		t.ComAt = &now
	}
}
