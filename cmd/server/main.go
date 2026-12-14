package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // PostgreSQL driver
	"golang.org/x/crypto/bcrypt"

	"secure-task-api/internal/auth"
	"secure-task-api/internal/config"
	"secure-task-api/internal/httpapi"
	"secure-task-api/internal/repository"
	"secure-task-api/internal/service"
	"secure-task-api/migrations"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if _, err := db.ExecContext(ctx, migrations.Schema); err != nil {
		return err
	}

	store := repository.NewPostgres(db)
	users, err := service.NewUsers(store, auth.BcryptHasher{Cost: bcrypt.DefaultCost})
	if err != nil {
		return err
	}
	if cfg.AdminEmail != "" && cfg.AdminPassword != "" {
		created, err := users.EnsureAdmin(ctx, cfg.AdminName, cfg.AdminEmail, cfg.AdminPassword)
		if err != nil {
			return err
		}
		if created {
			log.Print("admin account created")
		}
	}

	router := httpapi.NewRouter(users, service.NewTasks(store), auth.NewTokenManager(cfg.JWTSecret, cfg.TokenTTL))
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
	}
	log.Printf("listening on http://localhost:%s", cfg.Port)
	return server.ListenAndServe()
}
