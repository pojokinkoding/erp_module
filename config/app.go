package config

const (
	// Token config
	TOKEN_DURATION                  string = "3h"
	TOKEN_DURATION_REMEMBER         string = "3h"
	TOKEN_REFRESH_DURATION_REMEMBER string = "336h"
	TOKEN_REFRESH                   string = "24h"
	TOKEN_REFRESH_WEEKDAYS_DURATION string = "24h"
	TOKEN_REFRESH_WEEKEND_DURATION  string = "48h"

	KEY_PASETO_TOKEN         string = "TOKEN_SYMMETRIC_KEY"
	KEY_PASETO_TOKEN_REFRESH string = "TOKEN_SYMMETRIC_REFRESH_KEY"
)
