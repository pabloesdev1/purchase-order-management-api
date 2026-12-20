package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort  string
	PostgresURL string
	RedisAddr   string
	RedisPass   string
}

func Load() *Config {
	// 1. Carga el archivo .env de la raíz hacia las variables de entorno del proceso
	// Si no existe (ej. en producción con Docker), lo ignora y lee directo del sistema
	if err := godotenv.Load(); err != nil {
		log.Println("No se encontró archivo .env, leyendo variables del sistema...")
	}

	// 2. Lee cada variable usando os.LookupEnv o os.Getenv
	cfg := &Config{
		ServerPort:  getEnv("SERVER_PORT", "8080"),
		PostgresURL: mustGetEnv("POSTGRES_URL"),
		RedisAddr:   getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPass:   getEnv("REDIS_PASSWORD", ""),
	}

	return cfg
}

// getEnv lee una variable opcional y devuelve un valor por defecto si no existe
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		return value
	}
	return defaultValue
}

// mustGetEnv obliga a que la variable exista; si falta, detiene el arranque
func mustGetEnv(key string) string {
	value, exists := os.LookupEnv(key)
	if !exists || value == "" {
		log.Fatalf("Error crítico: la variable de entorno %s es obligatoria", key)
	}
	return value
}
