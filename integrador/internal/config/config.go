package config

import "os"

type Config struct {
	Addr     string
	MongoURI string
	MongoDB  string
}

func Load() Config {
	return Config{
		Addr:     env("APP_ADDR", ":8080"),
		MongoURI: env("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:  env("MONGO_DB", "notesapp"),
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
