package notes

import (
	"crypto/rand"
	"encoding/hex"
	"log"

	"notes-reminder-app/internal/shared/eventbus"
	"notes-reminder-app/internal/shared/events"
	"notes-reminder-app/internal/shared/pagination"
)

type Service struct {
	repo     *Repository
	eventBus eventbus.EventBus
}

func NewService(repo *Repository, eventBus eventbus.EventBus) *Service {
	return &Service{
		repo:     repo,
		eventBus: eventBus,
	}
}

func (s *Service) CreateNote(userID, title, content string) (*Note, error) {
	id, err := generateID()
	if err != nil {
		return nil, err
	}

	note := &Note{
		ID:      id,
		UserID:  userID,
		Title:   title,
		Content: content,
	}

	err = s.repo.Create(note)
	if err != nil {
		return nil, err
	}

	noteEvent := &events.NoteEvent{
		ID:        note.ID,
		UserID:    note.UserID,
		Title:     note.Title,
		Content:   note.Content,
		CreatedAt: note.CreatedAt,
		UpdatedAt: note.UpdatedAt,
	}

	if err := s.eventBus.Publish(events.NoteCreated, noteEvent); err != nil {
		log.Printf("Failed to publish note created event: %v", err)
	}

	return note, nil
}

func (s *Service) GetNote(userID, id string) (*Note, error) {
	return s.repo.GetByID(userID, id)
}

func (s *Service) GetAllNotesForUser(userID string) ([]*Note, error) {
	return s.repo.GetAllForUser(userID)
}

func (s *Service) GetNotesWithPaginationForUser(userID string, params pagination.Params) ([]*Note, pagination.Result, error) {
	notes, total, err := s.repo.GetPaginatedForUser(userID, params)
	if err != nil {
		return nil, pagination.Result{}, err
	}

	result := pagination.NewResult(params, total)
	return notes, result, nil
}

// Keep backward compatibility methods
func (s *Service) GetAllNotes() ([]*Note, error) {
	return s.repo.GetAll()
}

func (s *Service) GetNotesWithPagination(params pagination.Params) ([]*Note, pagination.Result, error) {
	notes, total, err := s.repo.GetPaginated(params)
	if err != nil {
		return nil, pagination.Result{}, err
	}

	result := pagination.NewResult(params, total)
	return notes, result, nil
}

func (s *Service) UpdateNote(userID, id, title, content string) (*Note, error) {
	note, err := s.repo.GetByID(userID, id)
	if err != nil {
		return nil, err
	}

	note.Title = title
	note.Content = content

	err = s.repo.Update(note)
	if err != nil {
		return nil, err
	}

	noteEvent := &events.NoteEvent{
		ID:        note.ID,
		UserID:    note.UserID,
		Title:     note.Title,
		Content:   note.Content,
		CreatedAt: note.CreatedAt,
		UpdatedAt: note.UpdatedAt,
	}

	if err := s.eventBus.Publish(events.NoteUpdated, noteEvent); err != nil {
		log.Printf("Failed to publish note updated event: %v", err)
	}

	return note, nil
}

func (s *Service) DeleteNote(userID, id string) error {
	note, err := s.repo.GetByID(userID, id)
	if err != nil {
		return err
	}

	err = s.repo.Delete(userID, id)
	if err != nil {
		return err
	}

	noteEvent := &events.NoteEvent{
		ID:        note.ID,
		UserID:    note.UserID,
		Title:     note.Title,
		Content:   note.Content,
		CreatedAt: note.CreatedAt,
		UpdatedAt: note.UpdatedAt,
	}

	if err := s.eventBus.Publish(events.NoteDeleted, noteEvent); err != nil {
		log.Printf("Failed to publish note deleted event: %v", err)
	}

	return nil
}

func generateID() (string, error) {
	bytes := make([]byte, 8)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
