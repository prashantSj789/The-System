package httpapi

import (
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"www.github.com/prashantSj789/the_system/internal/events"
	"www.github.com/prashantSj789/the_system/internal/service"
	"www.github.com/prashantSj789/the_system/models"
	"www.github.com/prashantSj789/the_system/repository"
)

type Server struct {
	questGenSvc   *service.QuestGenerationService
	taskSubmitSvc *service.TaskSubmissionService
	players       repository.PlayerRepository
	playerStats   repository.PlayerStatsRepository
	goals         repository.GoalRepository
	quests        repository.QuestRepository
	tasks         repository.TaskRepository
	assignments   repository.QuestAssignmentRepository
	auth          *AuthService
}

func NewServer(
	questGenSvc *service.QuestGenerationService,
	taskSubmitSvc *service.TaskSubmissionService,
	players repository.PlayerRepository,
	playerStats repository.PlayerStatsRepository,
	goals repository.GoalRepository,
	quests repository.QuestRepository,
	tasks repository.TaskRepository,
	assignments repository.QuestAssignmentRepository,
) *Server {
	return &Server{
		questGenSvc:   questGenSvc,
		taskSubmitSvc: taskSubmitSvc,
		players:       players,
		playerStats:   playerStats,
		goals:         goals,
		quests:        quests,
		tasks:         tasks,
		assignments:   assignments,
		auth:          NewAuthService(),
	}
}

func (s *Server) Router() *gin.Engine {
	r := gin.Default()

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.POST("/players/register", s.handleRegisterPlayer)
	r.GET("/docs", s.handleDocsIndex)
	r.GET("/docs/openapi.json", s.handleOpenAPI)

	auth := r.Group("/")
	auth.Use(s.auth.Middleware())
	auth.POST("/players/stats", s.handleCreateStats)
	auth.PUT("/players/stats", s.handleUpdateStats)
	auth.POST("/players/goals", s.handleCreateGoal)
	auth.GET("/players/goals", s.handleListGoals)
	auth.GET("/players/quests/today", s.handleGetTodayQuests)
	auth.GET("/players/assignments", s.handleListAssignments)
	auth.GET("/players/me", s.handleGetProfile)

	auth.POST("/quests/request", s.handleQuestRequest)
	auth.POST("/attempts/submit", s.handleSubmitAttempt)

	return r
}

type registerPlayerInput struct {
	Rank string `json:"rank"`
}

func (s *Server) handleRegisterPlayer(c *gin.Context) {
	var input registerPlayerInput
	_ = c.ShouldBindJSON(&input)

	player := &models.Player{
		ID:            uuid.New(),
		Level:         1,
		TotalXP:       0,
		Rank:          input.Rank,
		CurrentStreak: 0,
	}
	if err := s.players.Create(c.Request.Context(), player); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create player"})
		return
	}

	token, err := s.auth.IssueToken(player.ID.String())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to issue token"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"player_id": player.ID.String(), "token": token})
}

type createStatsInput struct {
	Strength     int `json:"strength"`
	Agility      int `json:"agility"`
	Intelligence int `json:"intelligence"`
	Discipline   int `json:"discipline"`
	Focus        int `json:"focus"`
}

func (s *Server) handleCreateStats(c *gin.Context) {
	playerIDRaw, ok := playerIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing player"})
		return
	}
	playerID, err := uuid.Parse(playerIDRaw)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid player_id"})
		return
	}

	var input createStatsInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	stats := &models.PlayerStats{
		ID:           uuid.New(),
		PlayerID:     playerID,
		Strength:     input.Strength,
		Agility:      input.Agility,
		Intelligence: input.Intelligence,
		Discipline:   input.Discipline,
		Focus:        input.Focus,
	}
	if err := s.playerStats.Create(c.Request.Context(), stats); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create stats"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"status": "created"})
}

func (s *Server) handleUpdateStats(c *gin.Context) {
	playerIDRaw, ok := playerIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing player"})
		return
	}
	playerID, err := uuid.Parse(playerIDRaw)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid player_id"})
		return
	}

	var input createStatsInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	stats, err := s.playerStats.GetByPlayerID(c.Request.Context(), playerID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "player stats not found"})
		return
	}

	stats.Strength = input.Strength
	stats.Agility = input.Agility
	stats.Intelligence = input.Intelligence
	stats.Discipline = input.Discipline
	stats.Focus = input.Focus

	if err := s.playerStats.Update(c.Request.Context(), stats); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update stats"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}

type createGoalInput struct {
	Title    string `json:"title"`
	Category string `json:"category"`
	Target   string `json:"target"`
	Priority int    `json:"priority"`
}

func (s *Server) handleCreateGoal(c *gin.Context) {
	playerIDRaw, ok := playerIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing player"})
		return
	}
	playerID, err := uuid.Parse(playerIDRaw)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid player_id"})
		return
	}

	var input createGoalInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	goal := &models.Goal{
		ID:       uuid.New(),
		PlayerID: playerID,
		Title:    input.Title,
		Category: input.Category,
		Target:   input.Target,
		Priority: input.Priority,
		Active:   true,
	}
	if err := s.goals.Create(c.Request.Context(), goal); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create goal"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"goal_id": goal.ID.String()})
}

func (s *Server) handleListGoals(c *gin.Context) {
	playerIDRaw, ok := playerIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing player"})
		return
	}
	playerID, err := uuid.Parse(playerIDRaw)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid player_id"})
		return
	}

	activeGoals, err := s.goals.GetActiveByPlayerID(c.Request.Context(), playerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load goals"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"goals": activeGoals})
}

func (s *Server) handleGetTodayQuests(c *gin.Context) {
	playerIDRaw, ok := playerIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing player"})
		return
	}
	playerID, err := uuid.Parse(playerIDRaw)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid player_id"})
		return
	}

	assignments, err := s.assignments.GetTodayByPlayerID(c.Request.Context(), playerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load assignments"})
		return
	}

	questIDs := make([]uuid.UUID, 0, len(assignments))
	for _, a := range assignments {
		questIDs = append(questIDs, a.QuestID)
	}
	quests, err := s.quests.ListByIDs(c.Request.Context(), questIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load quests"})
		return
	}

	questMap := map[uuid.UUID]models.Quest{}
	for _, q := range quests {
		questMap[q.ID] = q
	}

	type taskDTO struct {
		ID          string   `json:"id"`
		Title       string   `json:"title"`
		Description string   `json:"description"`
		Criteria    []string `json:"criteria"`
	}
	type questDTO struct {
		ID          string    `json:"id"`
		Type        string    `json:"type"`
		Difficulty  int       `json:"difficulty"`
		BaseXP      int       `json:"base_xp"`
		StatFocus   string    `json:"stat_focus"`
		Description string    `json:"description"`
		Tasks       []taskDTO `json:"tasks"`
	}
	type assignmentDTO struct {
		ID           string    `json:"id"`
		Status       string    `json:"status"`
		AssignedDate time.Time `json:"assigned_date"`
		Quest        questDTO  `json:"quest"`
	}

	out := make([]assignmentDTO, 0, len(assignments))
	for _, a := range assignments {
		q, ok := questMap[a.QuestID]
		if !ok {
			continue
		}
		tasks, err := s.tasks.ListByQuestID(c.Request.Context(), q.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load tasks"})
			return
		}
		taskDTOs := make([]taskDTO, 0, len(tasks))
		for _, t := range tasks {
			criteria := []string{}
			if len(t.Criteria) > 0 {
				_ = json.Unmarshal(t.Criteria, &criteria)
			}
			taskDTOs = append(taskDTOs, taskDTO{
				ID:          t.ID.String(),
				Title:       t.Title,
				Description: t.Description,
				Criteria:    criteria,
			})
		}
		out = append(out, assignmentDTO{
			ID:           a.ID.String(),
			Status:       a.Status,
			AssignedDate: a.AssignedDate,
			Quest: questDTO{
				ID:          q.ID.String(),
				Type:        q.Type,
				Difficulty:  q.Difficulty,
				BaseXP:      q.BaseXP,
				StatFocus:   q.StatFocus,
				Description: q.Description,
				Tasks:       taskDTOs,
			},
		})
	}

	c.JSON(http.StatusOK, gin.H{"assignments": out})
}

func (s *Server) handleListAssignments(c *gin.Context) {
	playerIDRaw, ok := playerIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing player"})
		return
	}
	playerID, err := uuid.Parse(playerIDRaw)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid player_id"})
		return
	}

	assignments, err := s.assignments.ListByPlayerID(c.Request.Context(), playerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load assignments"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"assignments": assignments})
}

type questRequestInput struct {
	Count           int               `json:"count"`
	HistorySummary  string            `json:"history_summary"`
	Weaknesses      []string          `json:"weaknesses"`
	AdditionalHints map[string]string `json:"additional_hints"`
}

func (s *Server) handleQuestRequest(c *gin.Context) {
	var input questRequestInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	playerIDRaw, ok := playerIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing player"})
		return
	}
	playerID, err := uuid.Parse(playerIDRaw)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid player_id"})
		return
	}

	player, err := s.players.GetByID(c.Request.Context(), playerID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "player not found"})
		return
	}

	stats, err := s.playerStats.GetByPlayerID(c.Request.Context(), playerID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "player stats not found"})
		return
	}

	activeGoals, err := s.goals.GetActiveByPlayerID(c.Request.Context(), playerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load goals"})
		return
	}

	goals := make([]events.GoalInput, 0, len(activeGoals))
	for _, g := range activeGoals {
		goals = append(goals, events.GoalInput{
			ID:       g.ID.String(),
			Title:    g.Title,
			Category: g.Category,
			Target:   g.Target,
			Priority: g.Priority,
		})
	}

	statsMap := map[string]int{
		"strength":     stats.Strength,
		"agility":      stats.Agility,
		"intelligence": stats.Intelligence,
		"discipline":   stats.Discipline,
		"focus":        stats.Focus,
	}

	count := input.Count
	if count <= 0 {
		count = 3
	}

	req := events.QuestGenerationRequest{
		UserID:          player.ID.String(),
		Goals:           goals,
		Level:           player.Level,
		Stats:           statsMap,
		HistorySummary:  input.HistorySummary,
		Weaknesses:      input.Weaknesses,
		Count:           count,
		RequestedAt:     time.Now().UTC(),
		AdditionalHints: input.AdditionalHints,
	}

	if err := s.questGenSvc.RequestQuests(c.Request.Context(), req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to enqueue quest generation"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{"status": "queued"})
}

type submitAttemptInput struct {
	AssignmentID string                 `json:"assignment_id"`
	TaskID       string                 `json:"task_id"`
	Proof        string                 `json:"proof"`
	Metrics      map[string]interface{} `json:"metrics"`
}

func (s *Server) handleSubmitAttempt(c *gin.Context) {
	var input submitAttemptInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	playerIDRaw, ok := playerIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing player"})
		return
	}
	playerID, err := uuid.Parse(playerIDRaw)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid player_id"})
		return
	}
	assignmentID, err := uuid.Parse(input.AssignmentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid assignment_id"})
		return
	}
	taskID, err := uuid.Parse(input.TaskID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task_id"})
		return
	}
	if input.Proof == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "proof is required"})
		return
	}

	attempt, err := s.taskSubmitSvc.SubmitAttempt(c.Request.Context(), service.SubmitAttemptInput{
		PlayerID:     playerID,
		AssignmentID: assignmentID,
		TaskID:       taskID,
		Proof:        input.Proof,
		Metrics:      input.Metrics,
	})
	if err != nil {
		if err == service.ErrAssignmentNotOwned {
			c.JSON(http.StatusForbidden, gin.H{"error": "assignment not owned"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to submit attempt"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"status":     "queued",
		"attempt_id": attempt.ID.String(),
	})
}

func (s *Server) handleGetProfile(c *gin.Context) {
	playerIDRaw, ok := playerIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing player"})
		return
	}
	playerID, err := uuid.Parse(playerIDRaw)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid player_id"})
		return
	}

	player, err := s.players.GetByID(c.Request.Context(), playerID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "player not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"player_id":      player.ID.String(),
		"level":          player.Level,
		"total_xp":       player.TotalXP,
		"current_streak": player.CurrentStreak,
		"rank":           player.Rank,
	})
}

func (s *Server) handleDocsIndex(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"openapi":     "/docs/openapi.json",
		"postman_tip": "Import /docs/openapi.json into Postman for collection setup.",
	})
}

func (s *Server) handleOpenAPI(c *gin.Context) {
	data, err := os.ReadFile("openapi/openapi.json")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "openapi spec not found"})
		return
	}
	c.Data(http.StatusOK, "application/json", data)
}
