package config

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
)

type ApiConfig struct {
	Env      string `env:"ENVIRONMENT" required:"true"`
	Server   Server
	PGConfig PostgresConfig
}

type Server struct {
	Port string `env:"API_PORT" default:"3000"`
}

type PostgresConfig struct {
	Host     string `env:"PG_HOST" required:"true"`
	Port     int    `env:"PG_PORT" default:"5432"`
	User     string `env:"PG_USER" required:"true"`
	Password string `env:"PG_PASSWORD" required:"true"`
	DBName   string `env:"PG_DBNAME" required:"true"`
	SSLMode  string `env:"PG_SSLMODE" required:"true"`
}

type Migration struct {
	Database     string `env:"DATABASE" default:"postgres"`
	DbURL        string `env:"DATABASE_URL" required:"true"`
	MigrationDir string `env:"MIGRATION_DIR" required:"true"`
}

func Load(cfg any) error {
	val := reflect.ValueOf(cfg)
	if val.Kind() != reflect.Pointer || val.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("config should be a pointer to a struct")
	}

	return populdateConfigFromEnv(val.Elem())
}

func populdateConfigFromEnv(val reflect.Value) error {
	typ := val.Type()
	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		fieldType := typ.Field(i)

		if field.Kind() == reflect.Struct {
			return populdateConfigFromEnv(field)
		}

		envKey := fieldType.Tag.Get("env")
		if envKey == "" {
			continue
		}

		envValue := os.Getenv(envKey)
		defaultValue := fieldType.Tag.Get("default")
		required := fieldType.Tag.Get("required") == "true"

		if envValue == "" {
			if defaultValue != "" {
				envKey = defaultValue
			} else if required {
				return fmt.Errorf("environment variable %s is requried but not set", envKey)
			} else {
				continue
			}
		}

		switch field.Kind() {
		case reflect.String:
			field.SetString(envValue)
		case reflect.Int:
			num, err := strconv.Atoi(envValue)
			if err != nil {
				return fmt.Errorf("environment variable %s must be an integer, got: %v, error: %v", envKey, envValue, err)
			}

			field.SetInt(int64(num))
		case reflect.Bool:
			b, err := strconv.ParseBool(envValue)
			if err != nil {
				return fmt.Errorf("environment variable %s must be boolean, got: %v, error: %v", envKey, envValue, err)
			}
			field.SetBool(b)

		default:
			return fmt.Errorf("environment variable %s has unsupported data type, got: %v", envKey, field.Kind())
		}
	}

	return nil
}
