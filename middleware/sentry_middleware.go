package middleware

import (
	"app/config"
	"app/logger"
	"github.com/getsentry/sentry-go"
	sentrygin "github.com/getsentry/sentry-go/gin"
	"github.com/gin-gonic/gin"
)

func SentrySetup(r *gin.Engine, cfg config.Config) {
	if err := sentry.Init(sentry.ClientOptions{
		Dsn: cfg.SentryDSN,
	}); err != nil {
		logger.Log.Error("Sentry initialization failed", "error", err)
	} else {
		logger.Log.Info("Sentry initialization success")
	}

	r.Use(sentrygin.New(sentrygin.Options{
		Repanic:         true,
		WaitForDelivery: true,
	}))
}
