package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds runtime settings for both the HTTP API and background worker.
type Config struct {
	AdminPassword     string
	DatabaseURL       string
	DBMaxConns        int32
	DBMinConns        int32
	RedisURL          string
	RedisTLSInsecure  bool
	BindHost          string
	APIPort           string
	LogFormat         string
	StaticDir         string
	EmbedWorker       bool
	EventBroker       string
	KafkaBrokers      []string
	KafkaTopic        string
	KafkaGroupID      string
	RateLimitMax      int
	RateLimitWindow   time.Duration
	WorkerPollEvery   time.Duration
	OutboxPollEvery   time.Duration
	WorkerPoolSize    int
	OutboxBatchSize   int
	OutboxMaxAttempts int
	OutboxBaseBackoff time.Duration
	RedisStreamKey    string
}

// Load reads configuration from .env (if present) and environment variables with safe local defaults.
func Load() Config {
	loadDotEnv(".env")

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		user := envOr("POSTGRES_USER", "postgres")
		pass := envOr("POSTGRES_PASSWORD", "postgres")
		host := envOr("POSTGRES_HOST", "localhost")
		port := envOr("POSTGRES_PORT", "5432")
		name := envOr("POSTGRES_DB", "ticketing")
		dbURL = fmt.Sprintf("postgresql://%s:%s@%s:%s/%s?sslmode=disable", user, pass, host, port, name)
	}

	rawBrokers := strings.TrimSpace(os.Getenv("KAFKA_BROKERS"))
	var kafkaBrokers []string
	if rawBrokers != "" {
		for _, b := range strings.Split(rawBrokers, ",") {
			if trimmed := strings.TrimSpace(b); trimmed != "" {
				kafkaBrokers = append(kafkaBrokers, trimmed)
			}
		}
	}

	onHeroku := strings.TrimSpace(os.Getenv("DYNO")) != ""
	defaultBindHost := "127.0.0.1"
	if onHeroku || strings.TrimSpace(os.Getenv("PORT")) != "" {
		defaultBindHost = "0.0.0.0"
	}

	apiPort := strings.TrimSpace(os.Getenv("PORT"))
	if apiPort == "" {
		apiPort = envOr("API_PORT", "3000")
	}

	defaultMaxConns, defaultMinConns := 40, 4
	if onHeroku {
		defaultMaxConns, defaultMinConns = 12, 2
	}

	redisURL := envOr("REDIS_URL", "redis://localhost:6379")
	defaultRedisTLSInsecure := strings.HasPrefix(strings.ToLower(strings.TrimSpace(redisURL)), "rediss://")

	return Config{
		AdminPassword:     strings.TrimSpace(os.Getenv("ADMIN_PASSWORD")),
		DatabaseURL:       dbURL,
		DBMaxConns:        int32(envInt("DB_MAX_CONNS", defaultMaxConns)),
		DBMinConns:        int32(envInt("DB_MIN_CONNS", defaultMinConns)),
		RedisURL:          redisURL,
		RedisTLSInsecure:  envBool("REDIS_TLS_INSECURE", defaultRedisTLSInsecure),
		BindHost:          envOr("BIND_HOST", defaultBindHost),
		APIPort:           apiPort,
		LogFormat:         envOr("LOG_FORMAT", "pretty"),
		StaticDir:         strings.TrimSpace(os.Getenv("STATIC_DIR")),
		EmbedWorker:       envBool("EMBED_WORKER", false),
		EventBroker:       strings.ToLower(envOr("EVENT_BROKER", "auto")),
		KafkaBrokers:      kafkaBrokers,
		KafkaTopic:        envOr("KAFKA_TOPIC", "flashsale.events"),
		KafkaGroupID:      envOr("KAFKA_GROUP_ID", "flashsale-telemetry"),
		RateLimitMax:      envInt("RATE_LIMIT_MAX", 60),
		RateLimitWindow:   time.Duration(envInt("RATE_LIMIT_WINDOW_SEC", 10)) * time.Second,
		WorkerPollEvery:   time.Duration(envInt("EXPIRATION_POLL_SEC", 10)) * time.Second,
		OutboxPollEvery:   time.Duration(envInt("OUTBOX_POLL_MS", 1000)) * time.Millisecond,
		WorkerPoolSize:    envInt("WORKER_POOL_SIZE", 8),
		OutboxBatchSize:   envInt("OUTBOX_BATCH_SIZE", 50),
		OutboxMaxAttempts: envInt("OUTBOX_MAX_ATTEMPTS", 5),
		OutboxBaseBackoff: time.Duration(envInt("OUTBOX_BASE_BACKOFF_MS", 500)) * time.Millisecond,
		RedisStreamKey:    envOr("REDIS_STREAM_KEY", "flashsale:events"),
	}
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key := strings.TrimSpace(k)
		val := strings.Trim(strings.TrimSpace(v), `"'`)
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(v)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func envBool(key string, fallback bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch v {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}
