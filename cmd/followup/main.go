package main

import (
	"log"
	"net/http"

	"github.com/lucattelli/followup/internal/config"
	"github.com/lucattelli/followup/internal/database"
	"github.com/lucattelli/followup/internal/handlers"
	"github.com/lucattelli/followup/internal/models"
	"github.com/lucattelli/followup/internal/web"
)

func main() {
	cfg := config.Load()

	db, err := database.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	if err := models.DeleteExpiredSessions(db); err != nil {
		log.Printf("warning: failed to clean up expired sessions: %v", err)
	}

	templates, err := web.LoadTemplates()
	if err != nil {
		log.Fatalf("load templates: %v", err)
	}

	h := &handlers.Handler{
		DB:           db,
		Templates:    templates,
		CookieSecure: cfg.SessionCookieSecure,
	}

	router := handlers.NewRouter(h)

	log.Printf("listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, router); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
