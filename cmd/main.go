// @title           Task Manager API
// @version         1.0
// @description     REST API для управления задачами
// @host            localhost:8080
// @BasePath        /

package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"task-manager/internal/config"
	"task-manager/internal/handler"
	"task-manager/internal/repository"
	"task-manager/internal/router"

	_ "task-manager/docs" // сгенерированная документация

	_ "github.com/lib/pq"
)

func main() {
	cfg := config.Load()

	db, err := sql.Open("postgres", cfg.DSN)
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}
	log.Println("✅ Connected to PostgreSQL")

	if err := runMigrations(db); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}
	log.Println("✅ Migrations applied")

	repo := repository.NewTaskRepository(db)
	handler := handler.NewTaskHandler(repo)
	mux := router.NewRouter(handler)

	addr := ":" + cfg.AppPort
	log.Printf("🚀 Server started on http://localhost%s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func runMigrations(db *sql.DB) error {
	migration, err := os.ReadFile("migrations/001_create_tasks.sql")
	if err != nil {
		return err
	}
	_, err = db.Exec(string(migration))
	return err
}
