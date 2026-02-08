package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"www.github.com/prashantSj789/the_system/internal/events"
	"www.github.com/prashantSj789/the_system/models"
	"www.github.com/prashantSj789/the_system/repository"
)

var (
	ErrAssignmentNotOwned = errors.New("assignment not owned by player")
)

type TaskSubmissionService struct {
	attempts    repository.QuestAttemptRepository
	assignments repository.QuestAssignmentRepository
	tasks       repository.TaskRepository
	outbox      repository.OutboxRepository
}

func NewTaskSubmissionService(
	attempts repository.QuestAttemptRepository,
	assignments repository.QuestAssignmentRepository,
	tasks repository.TaskRepository,
	outboxRepo repository.OutboxRepository,
) *TaskSubmissionService {
	return &TaskSubmissionService{
		attempts:    attempts,
		assignments: assignments,
		tasks:       tasks,
		outbox:      outboxRepo,
	}
}

type SubmitAttemptInput struct {
	PlayerID     uuid.UUID
	AssignmentID uuid.UUID
	TaskID       uuid.UUID
	Proof        string
	Metrics      map[string]interface{}
}

// SubmitAttempt creates a quest attempt and enqueues AI evaluation.
func (s *TaskSubmissionService) SubmitAttempt(ctx context.Context, input SubmitAttemptInput) (*models.QuestAttempt, error) {
	assignment, err := s.assignments.GetByID(ctx, input.AssignmentID)
	if err != nil {
		return nil, err
	}
	if assignment.PlayerID != input.PlayerID {
		return nil, ErrAssignmentNotOwned
	}

	task, err := s.tasks.GetByID(ctx, input.TaskID)
	if err != nil {
		return nil, err
	}

	attempt := &models.QuestAttempt{
		ID:                uuid.New(),
		PlayerID:          input.PlayerID,
		QuestAssignmentID: input.AssignmentID,
		TaskID:            input.TaskID,
		Proof:             input.Proof,
		Status:            "pending",
		CreatedAt:         time.Now().UTC(),
	}
	if err := s.attempts.Create(ctx, attempt); err != nil {
		return nil, err
	}

	criteria := []string{}
	if len(task.Criteria) > 0 {
		_ = json.Unmarshal(task.Criteria, &criteria)
	}

	req := events.TaskEvaluationRequest{
		AttemptID:   attempt.ID.String(),
		UserID:      input.PlayerID.String(),
		QuestID:     assignment.QuestID.String(),
		TaskID:      task.ID.String(),
		Task:        events.TaskOutput{Title: task.Title, Description: task.Description, Criteria: criteria},
		Proof:       input.Proof,
		Metrics:     input.Metrics,
		SubmittedAt: time.Now().UTC(),
	}

	data, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	if err := s.outbox.Enqueue(ctx, &models.OutboxEvent{
		ID:        uuid.New(),
		EventType: events.EventTaskEvaluationRequested,
		Payload:   string(data),
		Status:    "pending",
	}); err != nil {
		return nil, err
	}

	return attempt, nil
}
