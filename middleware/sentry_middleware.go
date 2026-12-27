package middleware

import (
	"log/slog"

	"github.com/getsentry/sentry-go"
	sentrygin "github.com/getsentry/sentry-go/gin"
	"github.com/gin-gonic/gin"
)

func SentrySetup(r *gin.Engine, sentryDSN string, logger *slog.Logger) {
	if err := sentry.Init(sentry.ClientOptions{
		Dsn: sentryDSN,
	}); err != nil {
		logger.Error("Sentry initialization failed", "error", err)
	} else {
		logger.Info("Sentry initialization success")
	}

	r.Use(sentrygin.New(sentrygin.Options{
		Repanic:         true,
		WaitForDelivery: true,
	}))
}
