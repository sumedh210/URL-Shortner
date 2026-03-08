package config

import (
	"os"
	"strconv"
)

type Config struct {
	ServerPort string
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
	RedisHost  string
	RedisPort  int
	RedisPassword string
	BaseURL   string
	Environment string
}

func getEnv(key string, defaultValue string) string {
	if value, exists:= os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
func getEnvAsInt(key string, defaultValue int) int {
	valStr := os.Getenv(key)
    val, err := strconv.Atoi(valStr)
    if err != nil {
        return defaultValue
    }
    return val
}

func Load() (*Config) {
	config := &Config{
		ServerPort:   getEnv("SERVER_PORT", "8080"),
		DBHost:       getEnv("DB_HOST", "localhost"),
		DBPort:       getEnvAsInt("DB_PORT", 5432),
		DBUser:       getEnv("DB_USER", "user"),
		DBPassword:   getEnv("DB_PASSWORD", "password"),
		DBName:       getEnv("DB_NAME", "url_shortener"),
		RedisHost:    getEnv("REDIS_HOST", "localhost"),
		RedisPort:    getEnvAsInt("REDIS_PORT", 6379),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		BaseURL:      getEnv("BASE_URL", "http://localhost:8080"),
		Environment:  getEnv("ENV", "development"),
	}
	return config
}