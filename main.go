package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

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

func logInit() (*os.File, error) {
	logFile, err := os.OpenFile("server.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	log.SetOutput(logFile)
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)

	return logFile, nil
}

func main() {
	logFile, err := logInit()
	if err != nil {
		log.Fatalf("Critical error during log setup: %v", err)
	}
	defer logFile.Close()

	err = godotenv.Load("./.env")
	if err != nil {
		log.Fatalf("Failed to load .env file: %v", err)
	}

	dbFile := os.Getenv("DB_FILE_NAME")
	if dbFile == "" {
		dbFile = "sqlite3.db"
	}

	if err := dbInit(dbFile); err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	defer db.Close()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Welcome to my blog!")
	})
	http.ListenAndServe("localhost:8080", nil)

	log.Println("Services initialized. Starting server...")
}
