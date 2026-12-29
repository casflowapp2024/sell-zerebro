package config

import (
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"zerebro/internal/enums"

	"github.com/joho/godotenv"
)

type Configuration struct {
	App       App
	HTTP      HTTP
	DB        DB
	Auth      Auth
	Agent     Agent
	Storage   Storage
	Messaging Messaging
}

type App struct {
	Env        string
	Name       string
	RootDomain string
}

type HTTP struct {
	Port               string
	CORSAllowedOrigins []string
}

type DB struct {
	Connection      string
	Host            string
	Port            string
	User            string
	Password        string
	Name            string
	SslMode         string
	TimeOut         string
	AppName         string
	MaxOpenConns    int32
	MaxIdleConns    int32
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

type Auth struct {
	JWTSecret       string
	AccessTTL       time.Duration
	RefreshTTL      time.Duration
	CookieSecure    bool
	CookieDomain    string
}

type Agent struct {
	ServiceURL     string
	InternalSecret string
}

type Storage struct {
	Bucket    string
	Region    string
	Endpoint  string
	AccessKey string
	SecretKey string
	PublicURL string
}

type Messaging struct {
	MetaAppSecret      string
	TokenEncryptionKey string
	AIDebounce         time.Duration
	WSTicketTTL        time.Duration
}

// Load reads every environment variable in one place (no other package may call os.Getenv).
func Load() *Configuration {
	_ = godotenv.Load()

	env := getEnv("APP_ENV", enums.EnvDevelopment)
	appName := getEnv("APP_NAME", enums.DefaultAppName)
	rootDomain := getEnv("ROOT_DOMAIN", enums.DefaultRootDomain)
	isProd := env == enums.EnvProduction

	cfg := &Configuration{
		App: App{
			Env:        env,
			Name:       appName,
			RootDomain: rootDomain,
		},
		HTTP: HTTP{
			Port:               getEnv("HTTP_PORT", enums.DefaultHTTPPort),
			CORSAllowedOrigins: splitCSV(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")),
		},
		DB: DB{
			Connection:      getEnv("DB_CONNECTION", enums.DefaultDBConnection),
			Host:            getEnv("DB_HOST", enums.DefaultDBHost),
			Port:            getEnv("DB_PORT", enums.DefaultDBPort),
			User:            getEnv("DB_USER", "zerebro"),
			Password:        getEnv("DB_PASSWORD", "zerebro_dev_password"),
			Name:            getEnv("DB_NAME", "zerebro"),
			SslMode:         getEnv("DB_SSL_MODE", enums.DefaultDBSSLMode),
			TimeOut:         getEnv("DB_TIMEOUT", enums.DefaultDBTimeout),
			AppName:         appName,
			MaxOpenConns:    int32(getEnvInt("DB_MAX_OPEN_CONNS", enums.DefaultDBMaxOpenConns)),
			MaxIdleConns:    int32(getEnvInt("DB_MAX_IDLE_CONNS", enums.DefaultDBMaxIdleConns)),
			ConnMaxLifetime: enums.DefaultDBConnMaxLifetime,
			ConnMaxIdleTime: enums.DefaultDBConnMaxIdleTime,
		},
		Auth: Auth{
			JWTSecret:    getEnv("JWT_SECRET", "dev-insecure-secret-change-me"),
			AccessTTL:    time.Duration(getEnvInt("JWT_ACCESS_TTL_MINUTES", enums.DefaultJWTAccessTTLMin)) * time.Minute,
			RefreshTTL:   time.Duration(getEnvInt("JWT_REFRESH_TTL_DAYS", enums.DefaultJWTRefreshTTLDays)) * 24 * time.Hour,
			CookieSecure: isProd,
			CookieDomain: getEnv("COOKIE_DOMAIN", ""),
		},
		Agent: Agent{
			ServiceURL:     strings.TrimRight(getEnv("AGENT_SERVICE_URL", "http://localhost:8000"), "/"),
			InternalSecret: getEnv("INTERNAL_AGENT_SECRET", "dev-internal-secret"),
		},
		Storage: Storage{
			Bucket:    getEnv("BUCKET_NAME", ""),
			Region:    getEnv("BUCKET_REGION", enums.DefaultBucketRegion),
			Endpoint:  getEnv("BUCKET_ENDPOINT", ""),
			AccessKey: getEnv("BUCKET_ACCESS_KEY_ID", ""),
			SecretKey: getEnv("BUCKET_SECRET_ACCESS_KEY", ""),
			PublicURL: strings.TrimRight(getEnv("BUCKET_PUBLIC_URL", ""), "/"),
		},
		Messaging: Messaging{
			MetaAppSecret:      getEnv("META_APP_SECRET", ""),
			TokenEncryptionKey: getEnv("WA_TOKEN_ENCRYPTION_KEY", ""),
			AIDebounce:         time.Duration(getEnvInt("WA_AI_DEBOUNCE_SECONDS", enums.DefaultAIDebounceSec)) * time.Second,
			WSTicketTTL:        time.Duration(getEnvInt("WS_TICKET_TTL_SECONDS", enums.DefaultWSTicketTTLSec)) * time.Second,
		},
	}

	if isProd && cfg.Auth.JWTSecret == "dev-insecure-secret-change-me" {
		slog.Warn("JWT_SECRET is using the development fallback in production")
	}
	if cfg.Messaging.TokenEncryptionKey == "" {
		// Derive deterministic fallback from JWT_SECRET in dev so encryption still works out of the box.
		cfg.Messaging.TokenEncryptionKey = cfg.Auth.JWTSecret
		if isProd {
			slog.Warn("WA_TOKEN_ENCRYPTION_KEY is not set; falling back to JWT_SECRET")
		}
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	n, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}
	return n
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
