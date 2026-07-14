package config

type mySqlConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
}

type mongodbCfg struct {
	Connection string
	Host       string
	Port       string
	User       string
	Password   string
	Database   string
}

type redisConfig struct {
	Host     string
	Port     string
	Password string
	Database string
}
