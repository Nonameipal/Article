package main

import (
	"Post/internal/app"
	"Post/internal/logger"
)

func main() {
	log := logger.GetLogger()

	if err := app.Run(); err != nil {
		log.Error().Err(err).Msg("application stopped")
	}
}
