package main

import (
	"aaapi/database"
	"aaapi/router"

	"go.uber.org/zap"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	zap.ReplaceGlobals(logger)

	db, err := database.Connect("identifier.sqlite")
	if err != nil {
		zap.L().Fatal("Failed to connect to database", zap.Error(err))
	}

	server := router.NewServer(db)
	if err := server.Run(); err != nil {
		zap.L().Fatal("Failed to start server", zap.Error(err))
	}
}
