package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"www.github.com/prashantSj789/the_system/models"
)

type GormPlayerRepository struct {
	db *gorm.DB
}

func NewPlayerRepository(db *gorm.DB) *GormPlayerRepository {
	return &GormPlayerRepository{db: db}
}

func (r *GormPlayerRepository) Create(ctx context.Context, player *models.Player) error {
	ensureUUID(&player.ID)
	return r.db.WithContext(ctx).Create(player).Error
}

func (r *GormPlayerRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Player, error) {
	var player models.Player
	if err := r.db.WithContext(ctx).First(&player, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &player, nil
}

func (r *GormPlayerRepository) Update(ctx context.Context, player *models.Player) error {
	return r.db.WithContext(ctx).Save(player).Error
}

type GormPlayerStatsRepository struct {
	db *gorm.DB
}

func NewPlayerStatsRepository(db *gorm.DB) *GormPlayerStatsRepository {
	return &GormPlayerStatsRepository{db: db}
}

func (r *GormPlayerStatsRepository) Create(ctx context.Context, stats *models.PlayerStats) error {
	ensureUUID(&stats.ID)
	return r.db.WithContext(ctx).Create(stats).Error
}

func (r *GormPlayerStatsRepository) GetByPlayerID(ctx context.Context, playerID uuid.UUID) (*models.PlayerStats, error) {
	var stats models.PlayerStats
	if err := r.db.WithContext(ctx).First(&stats, "player_id = ?", playerID).Error; err != nil {
		return nil, err
	}
	return &stats, nil
}

func (r *GormPlayerStatsRepository) Update(ctx context.Context, stats *models.PlayerStats) error {
	return r.db.WithContext(ctx).Save(stats).Error
}

type GormGoalRepository struct {
	db *gorm.DB
}

func NewGoalRepository(db *gorm.DB) *GormGoalRepository {
	return &GormGoalRepository{db: db}
}

func (r *GormGoalRepository) Create(ctx context.Context, goal *models.Goal) error {
	ensureUUID(&goal.ID)
	return r.db.WithContext(ctx).Create(goal).Error
}

func (r *GormGoalRepository) GetActiveByPlayerID(ctx context.Context, playerID uuid.UUID) ([]*models.Goal, error) {
	var goals []*models.Goal
	if err := r.db.WithContext(ctx).
		Where("player_id = ? AND active = ?", playerID, true).
		Find(&goals).Error; err != nil {
		return nil, err
	}
	return goals, nil
}

func (r *GormGoalRepository) Update(ctx context.Context, goal *models.Goal) error {
	return r.db.WithContext(ctx).Save(goal).Error
}

type GormQuestRepository struct {
	db *gorm.DB
}

func NewQuestRepository(db *gorm.DB) *GormQuestRepository {
	return &GormQuestRepository{db: db}
}

func (r *GormQuestRepository) Create(ctx context.Context, quest *models.Quest) error {
	ensureUUID(&quest.ID)
	return r.db.WithContext(ctx).Create(quest).Error
}

func (r *GormQuestRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Quest, error) {
	var quest models.Quest
	if err := r.db.WithContext(ctx).First(&quest, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &quest, nil
}

func (r *GormQuestRepository) ListByIDs(ctx context.Context, ids []uuid.UUID) ([]models.Quest, error) {
	var quests []models.Quest
	if len(ids) == 0 {
		return quests, nil
	}
	if err := r.db.WithContext(ctx).
		Where("id IN ?", ids).
		Find(&quests).Error; err != nil {
		return nil, err
	}
	return quests, nil
}

func (r *GormQuestRepository) ListByType(ctx context.Context, questType string) ([]*models.Quest, error) {
	var quests []*models.Quest
	if err := r.db.WithContext(ctx).
		Where("type = ?", questType).
		Find(&quests).Error; err != nil {
		return nil, err
	}
	return quests, nil
}

type GormQuestAssignmentRepository struct {
	db *gorm.DB
}

func NewQuestAssignmentRepository(db *gorm.DB) *GormQuestAssignmentRepository {
	return &GormQuestAssignmentRepository{db: db}
}

func (r *GormQuestAssignmentRepository) Assign(ctx context.Context, assignment *models.QuestAssignment) error {
	ensureUUID(&assignment.ID)
	return r.db.WithContext(ctx).Create(assignment).Error
}

func (r *GormQuestAssignmentRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.QuestAssignment, error) {
	var assignment models.QuestAssignment
	if err := r.db.WithContext(ctx).First(&assignment, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &assignment, nil
}

func (r *GormQuestAssignmentRepository) GetTodayByPlayerID(ctx context.Context, playerID uuid.UUID) ([]*models.QuestAssignment, error) {
	start, end := dayRangeUTC(time.Now().UTC())
	var assignments []*models.QuestAssignment
	if err := r.db.WithContext(ctx).
		Where("player_id = ? AND assigned_date >= ? AND assigned_date < ?", playerID, start, end).
		Find(&assignments).Error; err != nil {
		return nil, err
	}
	return assignments, nil
}

func (r *GormQuestAssignmentRepository) ListByPlayerID(ctx context.Context, playerID uuid.UUID) ([]*models.QuestAssignment, error) {
	var assignments []*models.QuestAssignment
	if err := r.db.WithContext(ctx).
		Where("player_id = ?", playerID).
		Order("assigned_date desc").
		Find(&assignments).Error; err != nil {
		return nil, err
	}
	return assignments, nil
}

func (r *GormQuestAssignmentRepository) UpdateStatus(ctx context.Context, assignmentID uuid.UUID, status string) error {
	return r.db.WithContext(ctx).
		Model(&models.QuestAssignment{}).
		Where("id = ?", assignmentID).
		Update("status", status).Error
}

type GormQuestAttemptRepository struct {
	db *gorm.DB
}

func NewQuestAttemptRepository(db *gorm.DB) *GormQuestAttemptRepository {
	return &GormQuestAttemptRepository{db: db}
}

func (r *GormQuestAttemptRepository) Create(ctx context.Context, attempt *models.QuestAttempt) error {
	ensureUUID(&attempt.ID)
	return r.db.WithContext(ctx).Create(attempt).Error
}

func (r *GormQuestAttemptRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.QuestAttempt, error) {
	var attempt models.QuestAttempt
	if err := r.db.WithContext(ctx).First(&attempt, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &attempt, nil
}

func (r *GormQuestAttemptRepository) UpdateEvaluation(
	ctx context.Context,
	id uuid.UUID,
	aiScore float64,
	confidence float64,
	suggestedXP int,
	reasoning string,
	feedback string,
	fraud bool,
	status string,
) error {
	return r.db.WithContext(ctx).
		Model(&models.QuestAttempt{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"ai_score":     aiScore,
			"confidence":   confidence,
			"suggested_xp": suggestedXP,
			"reasoning":    reasoning,
			"ai_feedback":  feedback,
			"fraud_flag":   fraud,
			"status":       status,
		}).Error
}

type GormXPTransactionRepository struct {
	db *gorm.DB
}

func NewXPTransactionRepository(db *gorm.DB) *GormXPTransactionRepository {
	return &GormXPTransactionRepository{db: db}
}

func (r *GormXPTransactionRepository) Add(ctx context.Context, tx models.XPTransaction) error {
	ensureUUID(&tx.ID)
	return r.db.WithContext(ctx).Create(&tx).Error
}

func (r *GormXPTransactionRepository) GetTotalXPByPlayerID(ctx context.Context, playerID uuid.UUID) (int, error) {
	var total int
	if err := r.db.WithContext(ctx).
		Model(&models.XPTransaction{}).
		Select("COALESCE(SUM(delta_xp), 0)").
		Where("player_id = ?", playerID).
		Scan(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

func (r *GormXPTransactionRepository) ListByPlayerID(ctx context.Context, playerID uuid.UUID) ([]models.XPTransaction, error) {
	var txs []models.XPTransaction
	if err := r.db.WithContext(ctx).
		Where("player_id = ?", playerID).
		Order("created_at desc").
		Find(&txs).Error; err != nil {
		return nil, err
	}
	return txs, nil
}

type GormPenaltyRepository struct {
	db *gorm.DB
}

func NewPenaltyRepository(db *gorm.DB) *GormPenaltyRepository {
	return &GormPenaltyRepository{db: db}
}

func (r *GormPenaltyRepository) Create(ctx context.Context, penalty *models.Penalty) error {
	ensureUUID(&penalty.ID)
	return r.db.WithContext(ctx).Create(penalty).Error
}

func (r *GormPenaltyRepository) ListByPlayerID(ctx context.Context, playerID uuid.UUID) ([]models.Penalty, error) {
	var penalties []models.Penalty
	if err := r.db.WithContext(ctx).
		Where("player_id = ?", playerID).
		Order("created_at desc").
		Find(&penalties).Error; err != nil {
		return nil, err
	}
	return penalties, nil
}

type GormTitleRepository struct {
	db *gorm.DB
}

func NewTitleRepository(db *gorm.DB) *GormTitleRepository {
	return &GormTitleRepository{db: db}
}

func (r *GormTitleRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Title, error) {
	var title models.Title
	if err := r.db.WithContext(ctx).First(&title, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &title, nil
}

func (r *GormTitleRepository) ListAll(ctx context.Context) ([]models.Title, error) {
	var titles []models.Title
	if err := r.db.WithContext(ctx).Order("name asc").Find(&titles).Error; err != nil {
		return nil, err
	}
	return titles, nil
}

type GormPlayerTitleRepository struct {
	db *gorm.DB
}

func NewPlayerTitleRepository(db *gorm.DB) *GormPlayerTitleRepository {
	return &GormPlayerTitleRepository{db: db}
}

func (r *GormPlayerTitleRepository) Assign(ctx context.Context, playerID, titleID uuid.UUID) error {
	player := models.Player{ID: playerID}
	title := models.Title{ID: titleID}
	return r.db.WithContext(ctx).Model(&player).Association("Titles").Append(&title)
}

func (r *GormPlayerTitleRepository) ListByPlayerID(ctx context.Context, playerID uuid.UUID) ([]models.Title, error) {
	var player models.Player
	if err := r.db.WithContext(ctx).
		Preload("Titles").
		First(&player, "id = ?", playerID).Error; err != nil {
		return nil, err
	}
	return player.Titles, nil
}

type GormTaskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) *GormTaskRepository {
	return &GormTaskRepository{db: db}
}

func (r *GormTaskRepository) Create(ctx context.Context, task *models.Task) error {
	ensureUUID(&task.ID)
	return r.db.WithContext(ctx).Create(task).Error
}

func (r *GormTaskRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Task, error) {
	var task models.Task
	if err := r.db.WithContext(ctx).First(&task, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *GormTaskRepository) ListByQuestID(ctx context.Context, questID uuid.UUID) ([]models.Task, error) {
	var tasks []models.Task
	if err := r.db.WithContext(ctx).
		Where("quest_id = ?", questID).
		Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

func ensureUUID(id *uuid.UUID) {
	if id == nil || *id != uuid.Nil {
		return
	}
	*id = uuid.New()
}

func dayRangeUTC(now time.Time) (time.Time, time.Time) {
	y, m, d := now.Date()
	start := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	return start, start.Add(24 * time.Hour)
}
