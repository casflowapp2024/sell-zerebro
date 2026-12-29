package river

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"zerebro/internal/core/domain"
	"zerebro/internal/core/port"
	"zerebro/internal/enums"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
	"github.com/riverqueue/river/rivertype"
)

// WAInboundProcessArgs carries an inbound Meta message for async processing.
type WAInboundProcessArgs struct {
	Message domain.InboundWAMessage `json:"message"`
}

func (WAInboundProcessArgs) Kind() string { return enums.RiverJobWAInboundProcess }

func (WAInboundProcessArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue:       enums.RiverQueueMessaging,
		MaxAttempts: 5,
	}
}

// WADebounceAIArgs collapses rapid consecutive customer messages into a single AI call.
type WADebounceAIArgs struct {
	OrgID          int64 `json:"org_id" river:"unique"`
	ConversationID int64 `json:"conversation_id" river:"unique"`
}

func (WADebounceAIArgs) Kind() string { return enums.RiverJobWADebounceAI }

func (WADebounceAIArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue:       enums.RiverQueueMessaging,
		MaxAttempts: 3,
		UniqueOpts: river.UniqueOpts{
			ByArgs:  true,
			ByQueue: true,
			ByState: []rivertype.JobState{
				rivertype.JobStateAvailable,
				rivertype.JobStateScheduled,
				rivertype.JobStatePending,
			},
		},
	}
}

type waInboundWorker struct {
	river.WorkerDefaults[WAInboundProcessArgs]
	getSvc func() port.WhatsAppService
}

func (w *waInboundWorker) Work(ctx context.Context, job *river.Job[WAInboundProcessArgs]) error {
	svc := w.getSvc()
	if svc == nil {
		return fmt.Errorf("whatsapp service not wired")
	}
	return svc.ProcessInbound(ctx, job.Args.Message)
}

type waDebounceAIWorker struct {
	river.WorkerDefaults[WADebounceAIArgs]
	getSvc func() port.WhatsAppService
}

func (w *waDebounceAIWorker) Work(ctx context.Context, job *river.Job[WADebounceAIArgs]) error {
	svc := w.getSvc()
	if svc == nil {
		return fmt.Errorf("whatsapp service not wired")
	}
	return svc.ProcessDebouncedAI(ctx, job.Args.OrgID, job.Args.ConversationID)
}

// Scheduler wraps a River client backed by the application's PostgreSQL 16 pool (zero Redis).
type Scheduler struct {
	client *river.Client[pgx.Tx]
	svc    port.WhatsAppService
}

func NewScheduler(ctx context.Context, pool *pgxpool.Pool) (*Scheduler, error) {
	driver := riverpgxv5.New(pool)

	migrator, err := rivermigrate.New(driver, nil)
	if err != nil {
		return nil, fmt.Errorf("river migrator init: %w", err)
	}
	if _, err := migrator.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		return nil, fmt.Errorf("river migrate up: %w", err)
	}

	s := &Scheduler{}
	workers := river.NewWorkers()
	river.AddWorker(workers, &waInboundWorker{getSvc: func() port.WhatsAppService { return s.svc }})
	river.AddWorker(workers, &waDebounceAIWorker{getSvc: func() port.WhatsAppService { return s.svc }})

	client, err := river.NewClient(driver, &river.Config{
		Logger: slog.Default(),
		Queues: map[string]river.QueueConfig{
			enums.RiverQueueMessaging: {MaxWorkers: enums.RiverMaxWorkers},
		},
		Workers: workers,
	})
	if err != nil {
		return nil, fmt.Errorf("river client init: %w", err)
	}
	s.client = client
	return s, nil
}

func (s *Scheduler) BindWhatsAppService(svc port.WhatsAppService) {
	s.svc = svc
}

func (s *Scheduler) Start(ctx context.Context) error {
	slog.Info("starting river messaging worker")
	return s.client.Start(ctx)
}

func (s *Scheduler) Stop(ctx context.Context) error {
	if s == nil || s.client == nil {
		return nil
	}
	return s.client.Stop(ctx)
}

func (s *Scheduler) EnqueueInbound(ctx context.Context, msg domain.InboundWAMessage) error {
	_, err := s.client.Insert(ctx, WAInboundProcessArgs{Message: msg}, nil)
	return err
}

func (s *Scheduler) EnqueueAIDebounce(ctx context.Context, orgID, convID int64, delay time.Duration) error {
	_, err := s.client.Insert(ctx, WADebounceAIArgs{
		OrgID:          orgID,
		ConversationID: convID,
	}, &river.InsertOpts{
		Queue:       enums.RiverQueueMessaging,
		ScheduledAt: time.Now().UTC().Add(delay),
	})
	return err
}
