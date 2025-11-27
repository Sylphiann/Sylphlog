package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Sylphiann/Sylphlog/internal/router"

	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func dbInit(dbFile string) error {
	var err error

	db, err = sql.Open("sqlite3", dbFile)
	if err != nil {
		return fmt.Errorf("error opening database: %w", err)
	}

	err = db.Ping()
	if err != nil {
		return fmt.Errorf("error pinging database: %w", err)
	}

	log.Println("Successfully connected to SQLite database:", dbFile)
	return nil
}

func logInit(logPath string) (*os.File, error) {
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	log.SetOutput(logFile)
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)

	return logFile, nil
}

func main() {
	if err := godotenv.Load("./.env"); err != nil {
		err = fmt.Errorf("critical: Failed to load .env file: %v", err)
		panic(err)
	}

	logPath := os.Getenv("LOG_PATH")
	if logPath == "" {
		logPath = "server.log"
	}

	logFile, err := logInit(logPath)
	if err != nil {
		err = fmt.Errorf("critical: Error during log setup: %v", err)
		panic(err)
	}
	defer logFile.Close()

	dbFile := os.Getenv("DB_PATH")
	if dbFile == "" {
		dbFile = "sqlite3.db"
	}

	if err := dbInit(dbFile); err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	defer db.Close()

	r := router.NewRouter()
	log.Println("Server starting on :8080...")
	if err := http.ListenAndServe("localhost:8080", r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
	log.Println("Server is running")
}
