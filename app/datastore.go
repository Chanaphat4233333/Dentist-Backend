package app

import (
	"Destist-Backend/pkg/database"
	gorm_logrus "Destist-Backend/pkg/gorm-logrus"
	"Destist-Backend/pkg/mongodb"
	"fmt"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/uptrace/opentelemetry-go-extra/otelgorm"

	"gorm.io/gorm"
)

type payloadDb struct {
	H      string
	P      string
	User   string
	Pass   string
	Name   string
	Debug  bool
	Logger *logrus.Entry
}

func (ctx *Context) NewMysqlDbClient(identifier string, payloadDb payloadDb) (*database.Client, error) {
	payloadDb.Logger.Infoln("[*] Initialize database", identifier)

	db := database.NewWithConfig(
		database.Config{
			Host:      payloadDb.H,
			Port:      payloadDb.P,
			Username:  payloadDb.User,
			Password:  payloadDb.Pass,
			Name:      payloadDb.Name,
			DebugMode: payloadDb.Debug,
		}, ctx.NewLogger(),
	)
	payloadDb.Logger.Infoln("[*] Connecting to database", identifier, "...")
	if err := db.ConnectWithGormConfig(gorm.Config{
		Logger: gorm_logrus.New(identifier, payloadDb.Logger, time.Second, ctx.Config.App.LogLevel == logrus.DebugLevel),
	}); err != nil {
		payloadDb.Logger.Errorln("[x] database", identifier, "connection error:", err.Error())
		return nil, err
	}

	// logger.Infoln("[*] Connected to database", identifier, ctx.Config.DBMain.Host, "name", ctx.Config.DBMain.Database)
	if ctx.Tracer != nil {
		_ = db.Ctx().Use(otelgorm.NewPlugin())
	}
	return &db, nil
}

func (ctx *Context) NewDBMainClient(logger *logrus.Entry) (*database.Client, error) {
	InsertPayload := payloadDb{
		H:      ctx.Config.DBMain.Host,
		P:      ctx.Config.DBMain.Port,
		User:   ctx.Config.DBMain.User,
		Pass:   ctx.Config.DBMain.Password,
		Name:   ctx.Config.DBMain.Database,
		Debug:  ctx.Config.App.IsDebug(),
		Logger: logger,
	}

	return ctx.NewMysqlDbClient("DBMain", InsertPayload)
}

func (ctx *Context) NewMongoClient(logger *logrus.Entry) (*mongodb.Client, error) {
	logger.Infoln("[*] Initialize mongodb datastore")
	dsn := ctx.Config.Mongo.Connection
	if dsn == "" {
		uri := fmt.Sprintf(
			"mongodb://%s:%s@%s:%s/%s?authSource=admin",
			ctx.Config.Mongo.User,
			ctx.Config.Mongo.Password,
			ctx.Config.Mongo.Host,
			ctx.Config.Mongo.Port,
			ctx.Config.Mongo.Database,
		)
		dsn = uri
	}

	cfg := mongodb.Config{
		Connection: &dsn,
		DbName:     ctx.Config.Mongo.Database,
	}

	c := mongodb.NewWithConfig(cfg)

	// Connect MongoDB
	if ctx.Config.App.Mode != "production" {
		if err := c.Connect(); err != nil {
			logger.Errorln("[*] mongo connection error:", err.Error())
			return nil, err
		}
	}

	// Migrate schemas
	// if err := c.MigrateSchemas([]mongodb.Migratable{
	// 	schemas.TransactionOpenApi{},
	// 	schemas.TransactionFrontWebApi{},
	// 	schemas.TransactionThirdPartyApi{},
	// 	schemas.TransactionDopa{},
	// }); err != nil {
	// 	logger.Errorln("[*] mongo migration error:", err.Error())
	// 	return nil, err
	// }

	return &c, nil
}
