package app

import (
	"Destist-Backend/config"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

type Context struct {
	Config *config.Config
	Router *fiber.App
	log    *logrus.Entry
	Tracer *sdktrace.TracerProvider
	// s3Client *s3.S3
}
type App struct {
	*Context
}

func New(cfg *config.Config) *App {
	l := logrus.New()
	l.SetLevel(cfg.App.LogLevel)
	return &App{Context: &Context{
		Config: cfg,
		log:    l.WithField("package", "app"),
	}}
}
