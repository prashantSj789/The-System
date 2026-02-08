package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"www.github.com/prashantSj789/the_system/internal/ai"
	"www.github.com/prashantSj789/the_system/internal/domain/evaluation"
	"www.github.com/prashantSj789/the_system/internal/domain/streak"
	"www.github.com/prashantSj789/the_system/internal/domain/xp"
	httpapi "www.github.com/prashantSj789/the_system/internal/http"
	"www.github.com/prashantSj789/the_system/internal/outbox"
	"www.github.com/prashantSj789/the_system/internal/service"
	"www.github.com/prashantSj789/the_system/repository"
)

func main() {
	fmt.Println("Hello, World")
	store, err := NewPostgresStore()
	if err != nil {
		log.Println("Error initializing PostgresStore:", err)
		return
	}

	defer func() {
		if err := store.Close(); err != nil {
			log.Println("Error closing DB:", err)
		} else {
			log.Println("Database connection closed")
		}
	}()
	err = store.Init()
	if err != nil {
		log.Println("Error during AutoMigrate:", err)
		return
	}
	log.Println("Database initialized successfully")

	aiURL := getenv("AI_SERVICE_URL", "http://localhost:8088")
	pollInterval := getenvDuration("OUTBOX_POLL_INTERVAL", 5*time.Second)
	batchSize := getenvInt("OUTBOX_BATCH_SIZE", 10)

	outboxRepo := repository.NewOutboxRepository(store.DB)
	aiClient := ai.NewClient(aiURL)
	dispatcher := outbox.NewDispatcher(outboxRepo)

	aiHandler := outbox.NewAIRequestHandler(aiClient, outboxRepo)
	dispatcher.Register("quest.generation.requested", aiHandler)
	dispatcher.Register("task.evaluation.requested", aiHandler)

	questRepo := repository.NewQuestRepository(store.DB)
	taskRepo := repository.NewTaskRepository(store.DB)
	assignmentRepo := repository.NewQuestAssignmentRepository(store.DB)
	attemptRepo := repository.NewQuestAttemptRepository(store.DB)
	playerRepo := repository.NewPlayerRepository(store.DB)
	playerStatsRepo := repository.NewPlayerStatsRepository(store.DB)
	goalRepo := repository.NewGoalRepository(store.DB)
	xpTxRepo := repository.NewXPTransactionRepository(store.DB)

	xpEngine := xp.NewDefault()
	streakEngine := streak.NewDefault()
	evalEngine := evaluation.NewDefault(xpEngine, streakEngine)
	attemptSvc := service.NewQuestAttemptService(
		attemptRepo,
		assignmentRepo,
		questRepo,
		playerRepo,
		xpTxRepo,
		evalEngine,
	)
	completionHandler := outbox.NewCompletionHandler(questRepo, taskRepo, assignmentRepo, attemptSvc)
	dispatcher.Register("quest.generation.completed", completionHandler)
	dispatcher.Register("task.evaluation.completed", completionHandler)

	worker := outbox.NewWorker(dispatcher, pollInterval, batchSize)

	ctx, cancel := context.WithCancel(context.Background())
	go worker.Run(ctx)

	questGenSvc := service.NewQuestGenerationService(outboxRepo)
	taskSubmitSvc := service.NewTaskSubmissionService(attemptRepo, assignmentRepo, taskRepo, outboxRepo)
	apiServer := httpapi.NewServer(questGenSvc, taskSubmitSvc, playerRepo, playerStatsRepo, goalRepo, questRepo, taskRepo, assignmentRepo)
	router := apiServer.Router()

	httpServer := &http.Server{
		Addr:    getenv("HTTP_ADDR", ":8080"),
		Handler: router,
	}
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	_ = httpServer.Shutdown(shutdownCtx)
}

func getenv(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}

func getenvInt(key string, fallback int) int {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	if parsed, err := strconv.Atoi(val); err == nil {
		return parsed
	}
	return fallback
}

func getenvDuration(key string, fallback time.Duration) time.Duration {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(val)
	if err != nil {
		return fallback
	}
	return parsed
}
