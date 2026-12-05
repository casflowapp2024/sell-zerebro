package enums

const (
	CookieAccessToken  = "zerebro_access_token"
	CookieRefreshToken = "zerebro_refresh_token"

	AuthBearerPrefix = "Bearer "
	HeaderAuth       = "Authorization"

	MinPasswordLength = 8
	MaxPasswordLength = 128

	Argon2Time    uint32 = 3
	Argon2Memory  uint32 = 64 * 1024
	Argon2Threads uint8  = 2
	Argon2KeyLen  uint32 = 32
	Argon2SaltLen        = 16

	RefreshTokenBytes = 32
)
