package main

import (
	"context"
	"f/api"
	"f/config"
	"f/internal/service"
	"f/internal/store"
	"f/internal/worker"
	"f/pkg/ai"
	"f/pkg/metrics"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()
	db, err := store.New(cfg.DataFile)
	if err != nil {
		log.Fatal(err)
	}
	reg := metrics.New()
	auth := service.NewAuth(db, time.Duration(cfg.TokenTTLHours)*time.Hour)
	families := service.NewFamilyService(db)
	tasks := service.NewTaskService(db)
	catalog := service.NewCatalogService()
	aiClient := ai.NewLocalClient()
	topics := service.NewTopicService(db, families, catalog, aiClient)
	compare := service.NewCompareService(db, families)
	reviews := service.NewReviewService(db, families)
	answers := service.NewResponseService(db, families)
	audio := service.NewAudioService(db, cfg.AudioDir, tasks, answers)
	books := service.NewBookService(db, families)
	stats := service.NewStatsService(db, families)
	safety := service.NewSafetyService()
	events := service.NewEventService(db)
	pulse := service.NewPulseService(db, families)
	guides := service.NewGuideService(db, families, safety)
	plans := service.NewPlanService(db, families, safety)
	insights := service.NewInsightService(db, families, pulse, safety)
	readiness := service.NewReadinessService(db, families)
	participation := service.NewParticipationService(db, families, safety)
	curation := service.NewCurationService(db, families)
	assets := http.StripPrefix("/", http.FileServer(http.Dir("./web")))
	handler := api.Router(api.New(db, auth, families, topics, reviews, answers, audio, books, stats, tasks, guides, safety, pulse, plans, events, insights, compare, readiness, participation, curation, reg), auth, cfg.MaxRequestsPerMinute, assets)
	server := &http.Server{Addr: cfg.Addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	go worker.NewQueue(db, tasks, audio, books, reg, time.Duration(cfg.WorkerIntervalSeconds)*time.Second).Run(ctx)
	log.Printf("family dialogue listening on %s", cfg.Addr)
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	<-ctx.Done()
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()
	_ = server.Shutdown(shutdownCtx)
	_ = os.Stdout.Sync()
}
