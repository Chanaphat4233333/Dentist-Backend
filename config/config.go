package config

import (
	"Destist-Backend/pkg/constant"
	"strings"

	"Destist-Backend/pkg/util"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

type Config struct {
	App    appConfig
	Secret secretCfg
	Server serverConfig
	DBMain mySqlConfig
	Mongo  mongodbCfg
	Cache  redisConfig
	Tracer tracerCfg
}

type appConfig struct {
	Name       string
	Version    string
	Mode       string
	PrefixPath string
	StorageDir string
	LogLevel   logrus.Level
}

type secretCfg struct {
	EncryptKey string
	JwtKey     string
}

func (c *appConfig) IsDebug() bool {
	return c.LogLevel == logrus.DebugLevel
}
func LoadConfig(file string, version string) *Config {
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	viper.SetConfigFile(file)
	err := viper.ReadInConfig()
	if err != nil {
		logrus.Fatalln("load config file error:", err.Error())
	}
	viper.SetDefault("app.name", "Dentist-Backend")
	viper.SetDefault("app.version", version)
	viper.SetDefault("add.mode", constant.DEV)
	viper.SetDefault("add.storage", "./storage")
	viper.SetDefault("app.log_level", "info")
	viper.SetDefault("app.prefix.path", "/api")

	viper.SetDefault("server.listen", constant.ServerListen)
	viper.SetDefault("server.port", constant.ServerPort)
	viper.SetDefault("server.timeout.write", constant.ServerTimeoutWrite)
	viper.SetDefault("server.timeout.idle", constant.ServerTimeoutIdle)
	viper.SetDefault("server.header", viper.GetString("app.name"))
	viper.SetDefault("server.proxy.header", fiber.HeaderXForwardedFor)
	viper.SetDefault("server.enable.cors", "false")

	viper.SetDefault("db.main.host", constant.MariadbHost)
	viper.SetDefault("db.main.port", constant.MariadbPort)
	viper.SetDefault("db.main.username", "")
	viper.SetDefault("db.main.password", "")
	viper.SetDefault("db.main.database", "")

	viper.SetDefault("mongo.connection", "")
	viper.SetDefault("mongo.host", "")
	viper.SetDefault("mongo.port", "")
	viper.SetDefault("mongo.username", "")
	viper.SetDefault("mongo.password", "")
	viper.SetDefault("mongo.database", "")

	viper.SetDefault("redis.host", constant.RedisHost)
	viper.SetDefault("redis.port", constant.RedisPort)
	viper.SetDefault("redis.password", constant.RedisPassword)
	viper.SetDefault("redis.database", constant.RedisDb)

	config := &Config{
		App: appConfig{
			Name:       viper.GetString("app.name"),
			Version:    viper.GetString("app.version"),
			Mode:       viper.GetString("app.mode"),
			PrefixPath: viper.GetString("app.prefix.path"),
			StorageDir: viper.GetString("app.storage"),
		},
		Secret: secretCfg{
			EncryptKey: viper.GetString("secret.encrypt.key"),
			JwtKey:     viper.GetString("secret.jwt.key"),
		},
		Server: serverConfig{
			ListenIp:     viper.GetString("server.listen"),
			Port:         viper.GetString("server.port"),
			TimeoutRead:  util.ParseDuration(viper.GetString("server.timeout.read")),
			TimeoutWrite: util.ParseDuration(viper.GetString("server.timeout.write")),
			TimeoutIdle:  util.ParseDuration(viper.GetString("server.timeout.idle")),
			ServerHeader: viper.GetString("server.header"),
			ProxyHeader:  viper.GetString("server.proxy.header"),
			EnableCORS:   viper.GetBool("server.enable.cors"),
		},
		DBMain: mySqlConfig{
			Host:     viper.GetString("db.main.host"),
			Port:     viper.GetString("db.main.port"),
			User:     viper.GetString("db.main.username"),
			Password: viper.GetString("db.main.password"),
			Database: viper.GetString("db.main.database"),
		},
		Mongo: mongodbCfg{
			Connection: viper.GetString("mongo.connection"),
			Host:       viper.GetString("mongo.host"),
			Port:       viper.GetString("mongo.port"),
			User:       viper.GetString("mongo.username"),
			Password:   viper.GetString("mongo.password"),
			Database:   viper.GetString("mongo.database"),
		},
		Cache: redisConfig{
			Host:     viper.GetString("redis.host"),
			Port:     viper.GetString("redis.port"),
			Password: viper.GetString("redis.password"),
			Database: viper.GetString("redis.database"),
		},
	}

	config.App.LogLevel, err = logrus.ParseLevel(viper.GetString("app.log.level"))
	if err != nil {
		config.App.LogLevel = logrus.InfoLevel
	}
	return config

}
