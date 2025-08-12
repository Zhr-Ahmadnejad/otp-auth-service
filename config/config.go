package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	RedisAddr     string
	RedisPass     string
	RedisHost     string
	RedisPort     string
	RedisPassword string

	JWTSecret string
	LogLevel  string
	AppEnv    string
}

func LoadConfig() *Config {
	_ = godotenv.Load() 

	cfg := &Config{
		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),

		RedisAddr:     os.Getenv("REDIS_ADDR"),
		RedisPass:     os.Getenv("REDIS_PASS"),
		RedisHost:     os.Getenv("REDIS_HOST"),
		RedisPort:     os.Getenv("REDIS_PORT"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),

		JWTSecret: os.Getenv("JWT_SECRET"),
		LogLevel:  os.Getenv("LOG_LEVEL"),
		AppEnv:    os.Getenv("APP_ENV"),
	}

	if (cfg.RedisHost == "" || cfg.RedisPort == "") && cfg.RedisAddr != "" {
		parts := strings.Split(cfg.RedisAddr, ":")
		if len(parts) == 2 {
			if cfg.RedisHost == "" {
				cfg.RedisHost = parts[0]
			}
			if cfg.RedisPort == "" {
				cfg.RedisPort = parts[1]
			}
		}
		if cfg.RedisPassword == "" && cfg.RedisPass != "" {
			cfg.RedisPassword = cfg.RedisPass
		}
	}

	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET is required (set in .env)")
	}

	return cfg
}
