package reminders

import (
	"time"
)

type Reminder struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`    // Username of the owner
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	DueDate   time.Time `json:"due_date"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Completed bool      `json:"completed"`
}
