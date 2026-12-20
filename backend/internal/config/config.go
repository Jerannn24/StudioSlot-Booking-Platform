package config

import (
    "log"
    "os"

    "github.com/joho/godotenv"
)

func Load() {
    if err := godotenv.Load(); err != nil {
        log.Println(".env not found; using environment variables")
    }
}

func Get(key string) string {
    return os.Getenv(key)
}