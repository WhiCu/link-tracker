package di

import (
	"fmt"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"go.uber.org/fx"
)

func DelayedStopApplication(cfg config.DelayedStop, sd fx.Shutdowner) error {
	time.Sleep(cfg.Delay)

	if err := sd.Shutdown(); err != nil {
		return fmt.Errorf("shutdown application: %w", err)
	}

	return nil
}

func StopFxModule() fx.Option {
	return fx.Module(
		"delayed-stop-app",
		fx.Provide(fx.Private, config.NewDelayedStop),
		fx.Invoke(DelayedStopApplication),
	)
}
