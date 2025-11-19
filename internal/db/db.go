package db

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/aresrolls/task-cli/pkg/task"
	bolt "go.etcd.io/bbolt"
)

const (
	dbFileName  = "tasks.db"
	tasksBucket = "Tasks"
	counterKey  = "Counter"
)

type DB struct {
	db *bolt.DB
}

func Init() (*DB, error) {
	// Store database in user's home directory
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get user home directory: %w", err)
	}

	dbPath := filepath.Join(home, ".task-cli", dbFileName)

	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create db directory: %w", err)
	}

	boltDB, err := bolt.Open(dbPath, 0600, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to open db: %w", err)
	}

	err = boltDB.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists([]byte(tasksBucket))
		return err
	})
	if err != nil {
		boltDB.Close()
		return nil, fmt.Errorf("failed to create tasks bucket: %w", err)
	}

	return &DB{db: boltDB}, nil
}

// Close closes the database connection
func (d *DB) Close() error {
	return d.db.Close()
}

// AddTask adds a new task to the database
func (d *DB) AddTask(desc string) (*task.Task, error) {
	var newTask *task.Task

	err := d.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(tasksBucket))

		id := d.getNextID(b)
		newTask = task.NewTask(id, desc)

		data, err := json.Marshal(newTask)
		if err != nil {
			return fmt.Errorf("failed to marshal task: %w", err)
		}

		return b.Put(itob(id), data)
	})

	return newTask, err
}

// AddSubTask creates a new task with a parent (subtask).
func (d *DB) AddSubTask(parentID int, desc string) (*task.Task, error) {
	var newTask *task.Task

	err := d.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(tasksBucket))

		// Ensure parent exists
		parentKey := itob(parentID)
		if b.Get(parentKey) == nil {
			return fmt.Errorf("parent task with ID %d not found", parentID)
		}

		id := d.getNextID(b)
		newTask = task.NewTask(id, desc, parentID)

		data, err := json.Marshal(newTask)
		if err != nil {
			return fmt.Errorf("failed to marshal task: %w", err)
		}

		return b.Put(itob(id), data)
	})

	return newTask, err
}

// getNextID retrieves and increments the task ID counter
func (d *DB) getNextID(b *bolt.Bucket) int {
	counter := b.Get([]byte(counterKey))
	var id int
	if counter == nil {
		id = 1
	} else {
		id = btoi(counter) + 1
	}
	b.Put([]byte(counterKey), itob(id))
	return id
}

// itob converts int to byte slice
func itob(v int) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, uint64(v))
	return b
}

// btoi converts byte slice to int
func btoi(b []byte) int {
	return int(binary.BigEndian.Uint64(b))
}

func (d *DB) GetAllTasks() ([]*task.Task, error) {
	var tasks []*task.Task

	err := d.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(tasksBucket))

		return b.ForEach(func(k, v []byte) error {
			// Skip the counter key
			if string(k) == counterKey {
				return nil
			}

			var t task.Task
			if err := json.Unmarshal(v, &t); err != nil {
				return err
			}

			tasks = append(tasks, &t)
			return nil
		})

	})

	return tasks, err
}

// CompleteTask marks a task as complete by ID
func (d *DB) CompleteTask(id int) error {
	return d.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(tasksBucket))

		key := itob(id)
		taskJSON := b.Get(key)
		if taskJSON == nil {
			return fmt.Errorf("task with ID %d not found", id)
		}

		var t task.Task
		if err := json.Unmarshal(taskJSON, &t); err != nil {
			return fmt.Errorf("failed to unmarshal task: %w", err)
		}

		t.Complete()

		updatedJSON, err := json.Marshal(&t)
		if err != nil {
			return err
		}

		return b.Put(key, updatedJSON)
	})
}

// CompleteTaskByDesc marks a task as complete by description
func (d *DB) CompleteTaskByDesc(desc string) error {
	return d.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(tasksBucket))

		var foundKey []byte
		var foundTask task.Task

		// Find task with matching description
		err := b.ForEach(func(k, v []byte) error {
			// Skip the counter key
			if string(k) == counterKey {
				return nil
			}

			var t task.Task
			if err := json.Unmarshal(v, &t); err != nil {
				return err
			}

			if t.Desc == desc {
				foundKey = k
				foundTask = t
				return nil // Stop iteration
			}
			return nil
		})

		if err != nil && err.Error() != "found" {
			return err
		}

		if foundKey == nil {
			return fmt.Errorf("task with description \"%s\" not found", desc)
		}

		foundTask.Complete()

		updatedJSON, err := json.Marshal(&foundTask)
		if err != nil {
			return err
		}

		return b.Put(foundKey, updatedJSON)
	})
}

func (d *DB) DeleteTask(id int) error {
	return d.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(tasksBucket))
		key := itob(id)
		taskJSON := b.Get(key)
		if taskJSON == nil {
			return fmt.Errorf("task with ID %d not found", id)
		}
		return b.Delete(key)
	})
}
