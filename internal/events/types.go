package events

import "time"

const (
	EventQuestGenerationRequested = "quest.generation.requested"
	EventQuestGenerationCompleted = "quest.generation.completed"

	EventTaskEvaluationRequested = "task.evaluation.requested"
	EventTaskEvaluationCompleted = "task.evaluation.completed"
)

type QuestGenerationRequest struct {
	UserID          string            `json:"user_id"`
	Goals           []GoalInput       `json:"goals"`
	Level           int               `json:"level"`
	Stats           map[string]int    `json:"stats"`
	HistorySummary  string            `json:"history_summary"`
	Weaknesses      []string          `json:"weaknesses"`
	Count           int               `json:"count"`
	RequestedAt     time.Time         `json:"requested_at"`
	AdditionalHints map[string]string `json:"additional_hints,omitempty"`
}

type GoalInput struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Category string `json:"category"`
	Target   string `json:"target"`
	Priority int    `json:"priority"`
}

type QuestGenerationResult struct {
	UserID      string        `json:"user_id"`
	Generated   []QuestOutput `json:"generated"`
	GeneratedAt time.Time     `json:"generated_at"`
}

type QuestOutput struct {
	Type        string       `json:"type"`
	Difficulty  int          `json:"difficulty"`
	BaseXP      int          `json:"base_xp"`
	StatFocus   string       `json:"stat_focus"`
	Description string       `json:"description"`
	Tasks       []TaskOutput `json:"tasks"`
}

type TaskOutput struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Criteria    []string `json:"criteria"`
}

type TaskEvaluationRequest struct {
	AttemptID   string                 `json:"attempt_id"`
	UserID      string                 `json:"user_id"`
	QuestID     string                 `json:"quest_id"`
	TaskID      string                 `json:"task_id"`
	Task        TaskOutput             `json:"task"`
	Proof       string                 `json:"proof"`
	Metrics     map[string]interface{} `json:"metrics,omitempty"`
	SubmittedAt time.Time              `json:"submitted_at"`
}

type TaskEvaluationResult struct {
	AttemptID   string    `json:"attempt_id"`
	Status      string    `json:"status"`
	Confidence  float64   `json:"confidence"`
	SuggestedXP int       `json:"suggested_xp"`
	Reasoning   string    `json:"reasoning"`
	Feedback    string    `json:"feedback"`
	FraudFlags  []string  `json:"fraud_flags,omitempty"`
	EvaluatedAt time.Time `json:"evaluated_at"`
}
