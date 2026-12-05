package enums

import "time"

const (
	EnvDevelopment = "development"
	EnvProduction  = "production"

	DefaultAppName            = "zerebro-api"
	DefaultHTTPPort           = "8080"
	DefaultRootDomain         = "zerebro.com"
	DefaultDBConnection       = "postgres"
	DefaultDBHost             = "localhost"
	DefaultDBPort             = "5432"
	DefaultDBSSLMode          = "disable"
	DefaultDBTimeout          = "30000"
	DefaultDBMaxOpenConns     = 20
	DefaultDBMaxIdleConns     = 4
	DefaultDBConnMaxLifetime  = 30 * time.Minute
	DefaultDBConnMaxIdleTime  = 5 * time.Minute
	DefaultJWTAccessTTLMin    = 15
	DefaultJWTRefreshTTLDays  = 30
	DefaultBucketRegion       = "auto"
	DefaultShutdownTimeoutSec = 15

	MigrationSourceName    = "iofs"
	DeleteObjectsBatchSize = 1000
	PgErrUniqueViolation   = "23505"

	HeaderRequestID      = "X-Request-ID"
	HeaderInternalSecret = "X-Internal-Secret"

	ContextKeyRequestID = "request_id"
	ContextKeyUserID    = "user_id"
	ContextKeyOrgID     = "org_id"
	ContextKeyOrgRole   = "org_role"
)
