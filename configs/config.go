package configs

import (
	"log"
	"os"
	"strconv"

	"gopkg.in/yaml.v2"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Sync     SyncConfig     `yaml:"sync"`
	API      APIConfig      `yaml:"api"`
}

type ServerConfig struct {
	Port int `yaml:"port"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
	SSLMode  string `yaml:"sslmode"`
}

type SyncConfig struct {
	Currencies   []string `yaml:"currencies"`
	CronSchedule string   `yaml:"cron_schedule"`
}

type APIConfig struct {
	BaseURL string `yaml:"base_url"`
}

var config *Config

func GetConfig() *Config {
	if config == nil {
		LoadConfig()
	}

	return config
}

func LoadConfig() {
	data, err := os.ReadFile("configs/config.yaml")
	if err != nil {
		log.Fatal("failed to read config file: ", err)
	}

	config = &Config{}
	if err = yaml.Unmarshal(data, config); err != nil {
		log.Fatal("failed to unmarshal config: ", err)
	}

	config.Server.Port = getEnvInt("SERVER_PORT", config.Server.Port)
	config.Database.Host = getEnv("DB_HOST", config.Database.Host)
	config.Database.Port = getEnvInt("DB_PORT", config.Database.Port)
	config.Database.User = getEnv("DB_USER", config.Database.User)
	config.Database.Password = getEnv("DB_PASSWORD", config.Database.Password)
	config.Database.DBName = getEnv("DB_NAME", config.Database.DBName)
	config.Database.SSLMode = getEnv("DB_SSLMODE", config.Database.SSLMode)
	config.API.BaseURL = getEnv("API_BASE_URL", config.API.BaseURL)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		parsed, err := strconv.Atoi(v)
		if err == nil {
			return parsed
		}
	}

	return fallback
}
