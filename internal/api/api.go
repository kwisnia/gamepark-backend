package api

import (
	"github.com/joho/godotenv"
	"github.com/kwisnia/inzynierka-backend/internal/api/router"
	"github.com/kwisnia/inzynierka-backend/internal/api/websocket"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/config"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/config/database"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/config/igdb"
	"log"
)

func Run() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not loaded (%v); using environment variables", err)
	}
	r := router.Setup()
	database.SetupDB()
	igdb.SetupClient()
	if config.GetEnv("ENABLE_IGDB_WEBHOOKS") == "true" {
		igdb.SetupWebhooks()
	}
	go websocket.ClientHub.Run()
	r.Run()
}
