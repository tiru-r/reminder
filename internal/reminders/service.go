package reminders

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"time"

	"notes-reminder-app/internal/shared/eventbus"
	"notes-reminder-app/internal/shared/events"
)

type Service struct {
	repo     *Repository
	eventBus eventbus.EventBus
}

func NewService(repo *Repository, eventBus eventbus.EventBus) *Service {
	service := &Service{
		repo:     repo,
		eventBus: eventBus,
	}

	go service.reminderChecker()

	return service
}

func (s *Service) CreateReminder(userID, title, content string, dueDate time.Time) (*Reminder, error) {
	id, err := generateID()
	if err != nil {
		return nil, err
	}

	reminder := &Reminder{
		ID:      id,
		UserID:  userID,
		Title:   title,
		Content: content,
		DueDate: dueDate,
	}

	err = s.repo.Create(reminder)
	if err != nil {
		return nil, err
	}

	reminderEvent := &events.ReminderEvent{
		ID:        reminder.ID,
		UserID:    reminder.UserID,
		Title:     reminder.Title,
		Content:   reminder.Content,
		DueDate:   reminder.DueDate,
		CreatedAt: reminder.CreatedAt,
		UpdatedAt: reminder.UpdatedAt,
		Completed: reminder.Completed,
	}

	if err := s.eventBus.Publish(events.ReminderCreated, reminderEvent); err != nil {
		log.Printf("Failed to publish reminder created event: %v", err)
	}

	return reminder, nil
}

func (s *Service) GetReminder(userID, id string) (*Reminder, error) {
	return s.repo.GetByID(userID, id)
}

func (s *Service) GetAllRemindersForUser(userID string) ([]*Reminder, error) {
	return s.repo.GetAllForUser(userID)
}

// Keep backward compatibility methods
func (s *Service) GetAllReminders() ([]*Reminder, error) {
	return s.repo.GetAll()
}

func (s *Service) GetUpcomingRemindersForUser(userID string) ([]*Reminder, error) {
	allReminders, err := s.repo.GetAllForUser(userID)
	if err != nil {
		return nil, err
	}

	var upcomingReminders []*Reminder
	now := time.Now()
	
	for _, reminder := range allReminders {
		// Include reminders that are not completed and due within the next 7 days
		if !reminder.Completed && reminder.DueDate.After(now) && reminder.DueDate.Before(now.AddDate(0, 0, 7)) {
			upcomingReminders = append(upcomingReminders, reminder)
		}
	}

	return upcomingReminders, nil
}

// Keep backward compatibility method
func (s *Service) GetUpcomingReminders() ([]*Reminder, error) {
	allReminders, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}

	var upcomingReminders []*Reminder
	now := time.Now()
	
	for _, reminder := range allReminders {
		// Include reminders that are not completed and due within the next 7 days
		if !reminder.Completed && reminder.DueDate.After(now) && reminder.DueDate.Before(now.AddDate(0, 0, 7)) {
			upcomingReminders = append(upcomingReminders, reminder)
		}
	}

	return upcomingReminders, nil
}

func (s *Service) UpdateReminder(userID, id, title, content string, dueDate time.Time) (*Reminder, error) {
	reminder, err := s.repo.GetByID(userID, id)
	if err != nil {
		return nil, err
	}

	reminder.Title = title
	reminder.Content = content
	reminder.DueDate = dueDate

	err = s.repo.Update(reminder)
	if err != nil {
		return nil, err
	}

	reminderEvent := &events.ReminderEvent{
		ID:        reminder.ID,
		UserID:    reminder.UserID,
		Title:     reminder.Title,
		Content:   reminder.Content,
		DueDate:   reminder.DueDate,
		CreatedAt: reminder.CreatedAt,
		UpdatedAt: reminder.UpdatedAt,
		Completed: reminder.Completed,
	}

	if err := s.eventBus.Publish(events.ReminderUpdated, reminderEvent); err != nil {
		log.Printf("Failed to publish reminder updated event: %v", err)
	}

	return reminder, nil
}

func (s *Service) CompleteReminder(userID, id string) (*Reminder, error) {
	reminder, err := s.repo.GetByID(userID, id)
	if err != nil {
		return nil, err
	}

	reminder.Completed = true

	err = s.repo.Update(reminder)
	if err != nil {
		return nil, err
	}

	reminderEvent := &events.ReminderEvent{
		ID:        reminder.ID,
		UserID:    reminder.UserID,
		Title:     reminder.Title,
		Content:   reminder.Content,
		DueDate:   reminder.DueDate,
		CreatedAt: reminder.CreatedAt,
		UpdatedAt: reminder.UpdatedAt,
		Completed: reminder.Completed,
	}

	if err := s.eventBus.Publish(events.ReminderUpdated, reminderEvent); err != nil {
		log.Printf("Failed to publish reminder updated event: %v", err)
	}

	return reminder, nil
}

func (s *Service) MarkIncomplete(userID, id string) (*Reminder, error) {
	reminder, err := s.repo.GetByID(userID, id)
	if err != nil {
		return nil, err
	}

	reminder.Completed = false

	err = s.repo.Update(reminder)
	if err != nil {
		return nil, err
	}

	reminderEvent := &events.ReminderEvent{
		ID:        reminder.ID,
		UserID:    reminder.UserID,
		Title:     reminder.Title,
		Content:   reminder.Content,
		DueDate:   reminder.DueDate,
		CreatedAt: reminder.CreatedAt,
		UpdatedAt: reminder.UpdatedAt,
		Completed: reminder.Completed,
	}

	if err := s.eventBus.Publish(events.ReminderUpdated, reminderEvent); err != nil {
		log.Printf("Failed to publish reminder updated event: %v", err)
	}

	return reminder, nil
}

func (s *Service) DeleteReminder(userID, id string) error {
	reminder, err := s.repo.GetByID(userID, id)
	if err != nil {
		return err
	}

	err = s.repo.Delete(userID, id)
	if err != nil {
		return err
	}

	reminderEvent := &events.ReminderEvent{
		ID:        reminder.ID,
		UserID:    reminder.UserID,
		Title:     reminder.Title,
		Content:   reminder.Content,
		DueDate:   reminder.DueDate,
		CreatedAt: reminder.CreatedAt,
		UpdatedAt: reminder.UpdatedAt,
		Completed: reminder.Completed,
	}

	if err := s.eventBus.Publish(events.ReminderDeleted, reminderEvent); err != nil {
		log.Printf("Failed to publish reminder deleted event: %v", err)
	}

	return nil
}

func (s *Service) reminderChecker() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		dueReminders, err := s.repo.GetDue()
		if err != nil {
			continue
		}

		for _, reminder := range dueReminders {
			reminderEvent := &events.ReminderEvent{
				ID:        reminder.ID,
				UserID:    reminder.UserID,
				Title:     reminder.Title,
				Content:   reminder.Content,
				DueDate:   reminder.DueDate,
				CreatedAt: reminder.CreatedAt,
				UpdatedAt: reminder.UpdatedAt,
				Completed: reminder.Completed,
			}

			if err := s.eventBus.Publish(events.ReminderTriggered, reminderEvent); err != nil {
				log.Printf("Failed to publish reminder triggered event: %v", err)
			}
		}
	}
}

func generateID() (string, error) {
	bytes := make([]byte, 8)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
