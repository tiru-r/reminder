package auth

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

func (r *Repository) CreateUser(user *User) error {
	if user == nil {
		return fmt.Errorf("user cannot be nil")
	}
	if user.Username == "" {
		return fmt.Errorf("username cannot be empty")
	}

	// Check if user already exists
	_, err := r.GetByUsername(user.Username)
	if err == nil {
		return fmt.Errorf("user already exists")
	}

	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	key := []byte(fmt.Sprintf("user:%s", user.Username))
	data, err := json.Marshal(user)
	if err != nil {
		return fmt.Errorf("failed to marshal user: %w", err)
	}

	if err := r.db.Set(key, data); err != nil {
		return fmt.Errorf("failed to store user: %w", err)
	}
	return nil
}

func (r *Repository) GetByUsername(username string) (*User, error) {
	if username == "" {
		return nil, fmt.Errorf("username cannot be empty")
	}

	key := []byte(fmt.Sprintf("user:%s", username))
	data, err := r.db.Get(key)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	var user User
	if err := json.Unmarshal(data, &user); err != nil {
		return nil, fmt.Errorf("failed to unmarshal user: %w", err)
	}

	return &user, nil
}

func (r *Repository) UpdateUser(user *User) error {
	if user == nil {
		return fmt.Errorf("user cannot be nil")
	}
	if user.Username == "" {
		return fmt.Errorf("username cannot be empty")
	}

	user.UpdatedAt = time.Now()

	key := []byte(fmt.Sprintf("user:%s", user.Username))
	data, err := json.Marshal(user)
	if err != nil {
		return fmt.Errorf("failed to marshal user: %w", err)
	}

	if err := r.db.Set(key, data); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	return nil
}

func (r *Repository) DeleteUser(username string) error {
	if username == "" {
		return fmt.Errorf("username cannot be empty")
	}

	key := []byte(fmt.Sprintf("user:%s", username))
	if err := r.db.Delete(key); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}