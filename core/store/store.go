package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"leafnode/core/model"

	bolt "go.etcd.io/bbolt"
)

var (
	tasksBucket = []byte("tasks")
	metaBucket  = []byte("meta")
)

type UndoOp struct {
	Op   string     `json:"op"` // "delete" | "update" | "add"
	Task model.Task `json:"task"`
}

type Store struct {
	db *bolt.DB
}

func DefaultPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "leafnode", "data.db")
}

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := bolt.Open(path, 0o600, nil)
	if err != nil {
		return nil, err
	}
	err = db.Update(func(tx *bolt.Tx) error {
		_, e := tx.CreateBucketIfNotExists(tasksBucket)
		if e != nil {
			return e
		}
		_, e = tx.CreateBucketIfNotExists(metaBucket)
		return e
	})
	if err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Add(t model.Task) (model.Task, error) {
	err := s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(tasksBucket)
		id, _ := b.NextSequence()
		t.ID = id
		buf, err := json.Marshal(t)
		if err != nil {
			return err
		}
		return b.Put(itob(id), buf)
	})
	return t, err
}

func (s *Store) List(showDone bool) ([]model.Task, error) {
	var out []model.Task
	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(tasksBucket)
		return b.ForEach(func(_, v []byte) error {
			var t model.Task
			if err := json.Unmarshal(v, &t); err != nil {
				return err
			}
			if t.Trashed {
				return nil
			}
			if !showDone && t.Done {
				return nil
			}
			out = append(out, t)
			return nil
		})
	})
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, err
}

func (s *Store) ListTrashed() ([]model.Task, error) {
	var out []model.Task
	err := s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(tasksBucket)
		return b.ForEach(func(_, v []byte) error {
			var t model.Task
			if err := json.Unmarshal(v, &t); err != nil {
				return err
			}
			if !t.Trashed {
				return nil
			}
			out = append(out, t)
			return nil
		})
	})
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, err
}

func (s *Store) Trash(id uint64) error {
	t, err := s.Get(id)
	if err != nil {
		return err
	}
	_ = s.pushUndo(UndoOp{Op: "update", Task: t})
	t.Trashed = true
	return s.Update(t)
}

func (s *Store) Restore(id uint64) error {
	t, err := s.Get(id)
	if err != nil {
		return err
	}
	t.Trashed = false
	return s.Update(t)
}

func (s *Store) Get(id uint64) (model.Task, error) {
	var t model.Task
	err := s.db.View(func(tx *bolt.Tx) error {
		v := tx.Bucket(tasksBucket).Get(itob(id))
		if v == nil {
			return fmt.Errorf("task %d not found", id)
		}
		return json.Unmarshal(v, &t)
	})
	return t, err
}

func (s *Store) Update(t model.Task) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		buf, err := json.Marshal(t)
		if err != nil {
			return err
		}
		return tx.Bucket(tasksBucket).Put(itob(t.ID), buf)
	})
}

func (s *Store) Delete(id uint64) error {
	if t, err := s.Get(id); err == nil {
		_ = s.pushUndo(UndoOp{Op: "delete", Task: t})
	}
	return s.db.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(tasksBucket).Delete(itob(id))
	})
}

func (s *Store) pushUndo(op UndoOp) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(metaBucket)
		buf, err := json.Marshal(op)
		if err != nil {
			return err
		}
		return b.Put([]byte("last_undo"), buf)
	})
}

// SavePrev should be called before done/edit so undo can restore.
func (s *Store) SavePrev(t model.Task) error { return s.pushUndo(UndoOp{Op: "update", Task: t}) }

func (s *Store) Undo() (string, error) {
	var op UndoOp
	err := s.db.View(func(tx *bolt.Tx) error {
		v := tx.Bucket(metaBucket).Get([]byte("last_undo"))
		if v == nil {
			return fmt.Errorf("nothing to undo")
		}
		return json.Unmarshal(v, &op)
	})
	if err != nil {
		return "", err
	}
	switch op.Op {
	case "delete":
		// re-insert deleted task
		err = s.db.Update(func(tx *bolt.Tx) error {
			buf, e := json.Marshal(op.Task)
			if e != nil {
				return e
			}
			return tx.Bucket(tasksBucket).Put(itob(op.Task.ID), buf)
		})
		if err != nil {
			return "", err
		}
		_ = s.clearUndo()
		return fmt.Sprintf("restored #%d %s", op.Task.ID, op.Task.Title), nil
	default: // "update", "add"
		if err := s.Update(op.Task); err != nil {
			return "", err
		}
		_ = s.clearUndo()
		return fmt.Sprintf("reverted #%d %s", op.Task.ID, op.Task.Title), nil
	}
}

func (s *Store) clearUndo() error {
	return s.db.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(metaBucket).Delete([]byte("last_undo"))
	})
}

func itob(v uint64) []byte {
	b := make([]byte, 8)
	for i := 7; i >= 0; i-- {
		b[i] = byte(v & 0xff)
		v >>= 8
	}
	return b
}
