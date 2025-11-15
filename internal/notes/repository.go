package notes

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"notes-reminder-app/internal/shared/database"
	"notes-reminder-app/internal/shared/pagination"
)

type Repository struct {
	db database.Database
}

func NewRepository(db database.Database) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(note *Note) error {
	if note == nil {
		return fmt.Errorf("note cannot be nil")
	}
	if note.ID == "" {
		return fmt.Errorf("note ID cannot be empty")
	}
	if note.UserID == "" {
		return fmt.Errorf("note UserID cannot be empty")
	}

	now := time.Now()
	note.CreatedAt = now
	note.UpdatedAt = now

	// Use user-scoped key: note:username:noteid
	key := []byte(fmt.Sprintf("note:%s:%s", note.UserID, note.ID))
	data, err := json.Marshal(note)
	if err != nil {
		return fmt.Errorf("failed to marshal note: %w", err)
	}

	if err := r.db.Set(key, data); err != nil {
		return fmt.Errorf("failed to store note: %w", err)
	}
	return nil
}

func (r *Repository) GetByID(userID, id string) (*Note, error) {
	if id == "" {
		return nil, fmt.Errorf("note ID cannot be empty")
	}
	if userID == "" {
		return nil, fmt.Errorf("userID cannot be empty")
	}

	key := []byte(fmt.Sprintf("note:%s:%s", userID, id))
	data, err := r.db.Get(key)
	if err != nil {
		return nil, fmt.Errorf("failed to get note: %w", err)
	}

	var note Note
	if err := json.Unmarshal(data, &note); err != nil {
		return nil, fmt.Errorf("failed to unmarshal note: %w", err)
	}

	return &note, nil
}

func (r *Repository) GetAllForUser(userID string) ([]*Note, error) {
	if userID == "" {
		return nil, fmt.Errorf("userID cannot be empty")
	}

	var notes []*Note
	prefix := []byte(fmt.Sprintf("note:%s:", userID))

	err := r.db.Scan(prefix, func(key, value []byte) error {
		var note Note
		if err := json.Unmarshal(value, &note); err != nil {
			return fmt.Errorf("failed to unmarshal note: %w", err)
		}
		notes = append(notes, &note)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to scan notes: %w", err)
	}

	// Sort by created date (newest first)
	sort.Slice(notes, func(i, j int) bool {
		return notes[i].CreatedAt.After(notes[j].CreatedAt)
	})

	return notes, nil
}

// Keep GetAll for backward compatibility / migration purposes
func (r *Repository) GetAll() ([]*Note, error) {
	var notes []*Note
	prefix := []byte("note:")

	err := r.db.Scan(prefix, func(key, value []byte) error {
		var note Note
		if err := json.Unmarshal(value, &note); err != nil {
			return fmt.Errorf("failed to unmarshal note: %w", err)
		}
		notes = append(notes, &note)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to scan notes: %w", err)
	}

	// Sort by created date (newest first)
	sort.Slice(notes, func(i, j int) bool {
		return notes[i].CreatedAt.After(notes[j].CreatedAt)
	})

	return notes, nil
}

func (r *Repository) GetPaginatedForUser(userID string, params pagination.Params) ([]*Note, int64, error) {
	// First get all notes for user
	allNotes, err := r.GetAllForUser(userID)
	if err != nil {
		return nil, 0, err
	}

	total := int64(len(allNotes))

	// Apply pagination
	start := params.Offset
	end := start + params.PageSize

	if start >= len(allNotes) {
		return []*Note{}, total, nil
	}

	if end > len(allNotes) {
		end = len(allNotes)
	}

	paginatedNotes := allNotes[start:end]
	return paginatedNotes, total, nil
}

// Keep GetPaginated for backward compatibility
func (r *Repository) GetPaginated(params pagination.Params) ([]*Note, int64, error) {
	// First get all notes
	allNotes, err := r.GetAll()
	if err != nil {
		return nil, 0, err
	}

	total := int64(len(allNotes))

	// Apply pagination
	start := params.Offset
	end := start + params.PageSize

	if start >= len(allNotes) {
		return []*Note{}, total, nil
	}

	if end > len(allNotes) {
		end = len(allNotes)
	}

	paginatedNotes := allNotes[start:end]
	return paginatedNotes, total, nil
}

func (r *Repository) Count() (int64, error) {
	count := int64(0)
	prefix := []byte("note:")

	err := r.db.Scan(prefix, func(key, value []byte) error {
		count++
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("failed to count notes: %w", err)
	}

	return count, nil
}

func (r *Repository) Update(note *Note) error {
	if note == nil {
		return fmt.Errorf("note cannot be nil")
	}
	if note.ID == "" {
		return fmt.Errorf("note ID cannot be empty")
	}
	if note.UserID == "" {
		return fmt.Errorf("note UserID cannot be empty")
	}

	note.UpdatedAt = time.Now()

	key := []byte(fmt.Sprintf("note:%s:%s", note.UserID, note.ID))
	data, err := json.Marshal(note)
	if err != nil {
		return fmt.Errorf("failed to marshal note: %w", err)
	}

	if err := r.db.Set(key, data); err != nil {
		return fmt.Errorf("failed to update note: %w", err)
	}
	return nil
}

func (r *Repository) Delete(userID, id string) error {
	if id == "" {
		return fmt.Errorf("note ID cannot be empty")
	}
	if userID == "" {
		return fmt.Errorf("userID cannot be empty")
	}

	key := []byte(fmt.Sprintf("note:%s:%s", userID, id))
	if err := r.db.Delete(key); err != nil {
		return fmt.Errorf("failed to delete note: %w", err)
	}
	return nil
}
