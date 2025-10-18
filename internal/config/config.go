package config

import (
    "fmt"
    "log"
    "os"
    "strconv"

    "gopkg.in/yaml.v3"
)

// Config содержит настройки всего приложения
type Config struct {
	Bot      BotConfig      `yaml:"bot"`
	Database DatabaseConfig `yaml:"database"`
	Payments PaymentsConfig `yaml:"payments"`
}

// BotConfig содержит настройки Telegram бота
type BotConfig struct {
	Token    string  `yaml:"token"`
	AdminIDs []int64 `yaml:"admin_ids"`
}

// DatabaseConfig содержит настройки базы данных
type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
	SSLMode  string `yaml:"sslmode"`
}

// PaymentsConfig содержит настройки платежей
type PaymentsConfig struct {
	Provider string `yaml:"provider"`
}

// GetConnectionString возвращает строку подключения к базе данных
func (dc *DatabaseConfig) GetConnectionString() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		dc.Host, dc.Port, dc.User, dc.Password, dc.DBName, dc.SSLMode)
}

// Load загружает конфигурацию из файла
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Printf("Error reading config file: %v", err)
		return nil, err
	}

    // Expand environment variables in the YAML content if present
    expanded := os.ExpandEnv(string(data))

    var config Config
    err = yaml.Unmarshal([]byte(expanded), &config)
	if err != nil {
		log.Printf("Error unmarshaling config: %v", err)
		return nil, err
	}

    // Allow environment variables to override YAML values
    applyEnvOverrides(&config)

	return &config, nil
}

// applyEnvOverrides updates configuration values from environment variables when provided.
func applyEnvOverrides(cfg *Config) {
    if v := os.Getenv("BOT_TOKEN"); v != "" {
        cfg.Bot.Token = v
    }

    if v := os.Getenv("DB_HOST"); v != "" {
        cfg.Database.Host = v
    }

    if v := os.Getenv("DB_PORT"); v != "" {
        if p, err := strconv.Atoi(v); err == nil {
            cfg.Database.Port = p
        } else {
            log.Printf("Invalid DB_PORT value %q: %v", v, err)
        }
    }

    if v := os.Getenv("DB_USER"); v != "" {
        cfg.Database.User = v
    }

    if v := os.Getenv("DB_PASSWORD"); v != "" {
        cfg.Database.Password = v
    }

    if v := os.Getenv("DB_NAME"); v != "" {
        cfg.Database.DBName = v
    }

    if v := os.Getenv("DB_SSLMODE"); v != "" {
        cfg.Database.SSLMode = v
    }
}
