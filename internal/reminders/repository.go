package reminders

import (
	"encoding/json"
	"fmt"
	"time"

	"notes-reminder-app/internal/shared/database"
)

type Repository struct {
	db database.Database
}

func NewRepository(db database.Database) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(reminder *Reminder) error {
	if reminder == nil {
		return fmt.Errorf("reminder cannot be nil")
	}
	if reminder.ID == "" {
		return fmt.Errorf("reminder ID cannot be empty")
	}
	if reminder.UserID == "" {
		return fmt.Errorf("reminder UserID cannot be empty")
	}

	now := time.Now()
	reminder.CreatedAt = now
	reminder.UpdatedAt = now

	// Use user-scoped key: reminder:username:reminderid
	key := []byte(fmt.Sprintf("reminder:%s:%s", reminder.UserID, reminder.ID))
	data, err := json.Marshal(reminder)
	if err != nil {
		return fmt.Errorf("failed to marshal reminder: %w", err)
	}

	if err := r.db.Set(key, data); err != nil {
		return fmt.Errorf("failed to save reminder: %w", err)
	}
	return nil
}

func (r *Repository) GetByID(userID, id string) (*Reminder, error) {
	if id == "" {
		return nil, fmt.Errorf("reminder ID cannot be empty")
	}
	if userID == "" {
		return nil, fmt.Errorf("userID cannot be empty")
	}

	key := []byte(fmt.Sprintf("reminder:%s:%s", userID, id))
	data, err := r.db.Get(key)
	if err != nil {
		return nil, fmt.Errorf("failed to get reminder: %w", err)
	}

	var reminder Reminder
	if err := json.Unmarshal(data, &reminder); err != nil {
		return nil, fmt.Errorf("failed to unmarshal reminder: %w", err)
	}

	return &reminder, nil
}

func (r *Repository) GetAllForUser(userID string) ([]*Reminder, error) {
	if userID == "" {
		return nil, fmt.Errorf("userID cannot be empty")
	}

	var reminders []*Reminder
	prefix := []byte(fmt.Sprintf("reminder:%s:", userID))

	err := r.db.Scan(prefix, func(key, value []byte) error {
		var reminder Reminder
		if err := json.Unmarshal(value, &reminder); err != nil {
			return fmt.Errorf("failed to unmarshal reminder: %w", err)
		}
		reminders = append(reminders, &reminder)
		return nil
	})

	return reminders, err
}

// Keep GetAll for backward compatibility / migration purposes
func (r *Repository) GetAll() ([]*Reminder, error) {
	var reminders []*Reminder
	prefix := []byte("reminder:")

	err := r.db.Scan(prefix, func(key, value []byte) error {
		var reminder Reminder
		if err := json.Unmarshal(value, &reminder); err != nil {
			return fmt.Errorf("failed to unmarshal reminder: %w", err)
		}
		reminders = append(reminders, &reminder)
		return nil
	})

	return reminders, err
}

func (r *Repository) GetDueForUser(userID string) ([]*Reminder, error) {
	if userID == "" {
		return nil, fmt.Errorf("userID cannot be empty")
	}

	var dueReminders []*Reminder
	prefix := []byte(fmt.Sprintf("reminder:%s:", userID))
	now := time.Now()

	err := r.db.Scan(prefix, func(key, value []byte) error {
		var reminder Reminder
		if err := json.Unmarshal(value, &reminder); err != nil {
			return err
		}
		if !reminder.Completed && reminder.DueDate.Before(now) {
			dueReminders = append(dueReminders, &reminder)
		}
		return nil
	})

	return dueReminders, err
}

// Keep GetDue for backward compatibility
func (r *Repository) GetDue() ([]*Reminder, error) {
	var dueReminders []*Reminder
	prefix := []byte("reminder:")
	now := time.Now()

	err := r.db.Scan(prefix, func(key, value []byte) error {
		var reminder Reminder
		if err := json.Unmarshal(value, &reminder); err != nil {
			return err
		}
		if !reminder.Completed && reminder.DueDate.Before(now) {
			dueReminders = append(dueReminders, &reminder)
		}
		return nil
	})

	return dueReminders, err
}

func (r *Repository) Update(reminder *Reminder) error {
	if reminder == nil {
		return fmt.Errorf("reminder cannot be nil")
	}
	if reminder.ID == "" {
		return fmt.Errorf("reminder ID cannot be empty")
	}
	if reminder.UserID == "" {
		return fmt.Errorf("reminder UserID cannot be empty")
	}

	reminder.UpdatedAt = time.Now()

	key := []byte(fmt.Sprintf("reminder:%s:%s", reminder.UserID, reminder.ID))
	data, err := json.Marshal(reminder)
	if err != nil {
		return fmt.Errorf("failed to marshal reminder: %w", err)
	}

	if err := r.db.Set(key, data); err != nil {
		return fmt.Errorf("failed to update reminder: %w", err)
	}
	return nil
}

func (r *Repository) Delete(userID, id string) error {
	if id == "" {
		return fmt.Errorf("reminder ID cannot be empty")
	}
	if userID == "" {
		return fmt.Errorf("userID cannot be empty")
	}

	key := []byte(fmt.Sprintf("reminder:%s:%s", userID, id))
	if err := r.db.Delete(key); err != nil {
		return fmt.Errorf("failed to delete reminder: %w", err)
	}
	return nil
}
