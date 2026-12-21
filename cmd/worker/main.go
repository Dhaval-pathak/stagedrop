package main

import (
	"context"
	"crypto/tls"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Dhaval-pathak/flash-sale-ticketing-system/internal/config"
	"github.com/Dhaval-pathak/flash-sale-ticketing-system/internal/logger"
	"github.com/Dhaval-pathak/flash-sale-ticketing-system/internal/store"
	"github.com/Dhaval-pathak/flash-sale-ticketing-system/internal/worker"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogFormat, os.Stdout)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbStore, err := connectPostgres(ctx, cfg, log)
	if err != nil {
		log.Error("worker failed connecting to postgres", "error", err)
		os.Exit(1)
	}
	defer dbStore.Close()

	if err := dbStore.EnsureSchemaAndSeed(ctx); err != nil {
		log.Error("worker failed schema check", "error", err)
		os.Exit(1)
	}

	var publisher worker.EventPublisher = worker.NewLogPublisher(log)
	usingKafka := false

	if (cfg.EventBroker == "kafka" || cfg.EventBroker == "auto") && len(cfg.KafkaBrokers) > 0 {
		if kPub, kErr := worker.NewKafkaPublisher(ctx, cfg.KafkaBrokers, cfg.KafkaTopic); kErr == nil {
			defer kPub.Close()
			publisher = kPub
			usingKafka = true
			log.Info("worker publishing outbox events to Kafka", "brokers", cfg.KafkaBrokers, "topic", cfg.KafkaTopic)
		} else {
			log.Warn("kafka unavailable; checking redis fallback", "error", kErr)
		}
	}

	if !usingKafka {
		if opts, err := redis.ParseURL(cfg.RedisURL); err == nil {
			if cfg.RedisTLSInsecure {
				if opts.TLSConfig == nil {
					opts.TLSConfig = &tls.Config{InsecureSkipVerify: true}
				} else {
					opts.TLSConfig.InsecureSkipVerify = true
				}
			}
			rdb := redis.NewClient(opts)
			defer func() { _ = rdb.Close() }()
			pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			if err := rdb.Ping(pingCtx).Err(); err == nil {
				publisher = worker.NewRedisStreamPublisher(rdb, cfg.RedisStreamKey)
				log.Info("worker publishing outbox events to Redis", "stream", cfg.RedisStreamKey)
			} else {
				log.Warn("redis unreachable; using structured log outbox sink", "error", err)
			}
			cancel()
		}
	}

	engine := worker.NewEngine(dbStore, publisher, worker.Options{
		PoolSize:        cfg.WorkerPoolSize,
		BatchSize:       cfg.OutboxBatchSize,
		MaxAttempts:     cfg.OutboxMaxAttempts,
		BaseBackoff:     cfg.OutboxBaseBackoff,
		OutboxPollEvery: cfg.OutboxPollEvery,
		ExpirePollEvery: cfg.WorkerPollEvery,
		Logger:          log,
	})

	if err := engine.Run(ctx); err != nil {
		log.Error("worker stopped with error", "error", err)
		os.Exit(1)
	}
}

func connectPostgres(ctx context.Context, cfg config.Config, log *slog.Logger) (*store.Store, error) {
	var lastErr error
	for attempt := 1; attempt <= 10; attempt++ {
		s, err := store.NewWithOptions(ctx, cfg.DatabaseURL, store.PoolOptions{
			MaxConns: cfg.DBMaxConns,
			MinConns: cfg.DBMinConns,
		})
		if err == nil {
			return s, nil
		}
		lastErr = err
		log.Warn("worker waiting for postgres", "attempt", attempt, "error", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
	return nil, lastErr
}
