package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port     string
	MongoURI string
	MongoDB  string
}

func Load() Config {
	if err := godotenv.Load(); err != nil {
		log.Printf("no .env file loaded: %v", err)
	}

	uri := os.Getenv("MONGO_DB_URL")
	uri = strings.Replace(uri, "<db_username>", os.Getenv("MONGO_DB_USERNAME"), 1)
	uri = strings.Replace(uri, "<db_password>", os.Getenv("MONGO_DB_PASSWORD"), 1)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mongoDB := os.Getenv("MONGO_DB_NAME")
	if mongoDB == "" {
		mongoDB = "products"
	}

	return Config{Port: port, MongoURI: uri, MongoDB: mongoDB}
}
