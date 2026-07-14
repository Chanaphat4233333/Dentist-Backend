package constant

const (
	DEV  = "development"
	PROD = "production"

	ServerListen       = "0.0.0.0"
	ServerPort         = "8000"
	ServerTimeoutRead  = "15s"
	ServerTimeoutWrite = "15s"
	ServerTimeoutIdle  = "60s"

	MariadbHost = "127.0.0.1"
	MariadbPort = "3306"

	RedisHost     = "127.0.0.1"
	RedisPort     = "6379"
	RedisPassword = "pass"
	RedisDb       = "0"
)
