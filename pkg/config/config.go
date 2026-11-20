package config

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Common struct {
	ServiceName     string        `mapstructure:"service_name"`
	Env             string        `mapstructure:"env"`
	LogLevel        string        `mapstructure:"log_level"`
	HTTPAddr        string        `mapstructure:"http_addr"`
	GRPCAddr        string        `mapstructure:"grpc_addr"`
	ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout"`
	PGDSN           string        `mapstructure:"pg_dsn"`
	PGMaxConns      int           `mapstructure:"pg_max_conns"`
}

type Loader struct {
	v *viper.Viper
}

func NewLoader(service string) *Loader {
	v := viper.New()

	// слой 1 — умолчания
	// каждый ключ ОБЯЗАН быть здесь, иначе ENV для него молча не сработает
	v.SetDefault("service_name", service)
	v.SetDefault("env", "dev")
	v.SetDefault("log_level", "debug")
	v.SetDefault("http_addr", ":8081")
	v.SetDefault("grpc_addr", ":9000")
	v.SetDefault("shutdown_timeout", "20s")
	v.SetDefault("pg_dsn", "postgres://kickshare:kickshare@localhost:5432/auth?sslmode=disable")
	v.SetDefault("pg_max_conns", 10)

	// слой 2 — файл configs/<service>.yaml, его может не быть
	v.SetConfigName(service)
	v.SetConfigType("yaml")
	v.AddConfigPath("./configs")
	v.AddConfigPath(".")

	// слой 3 — переменные окружения
	v.SetEnvPrefix("KICKSHARE") //мега умная идея чтобы не путать системный path и kicksharepath и тд
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	return &Loader{v: v}
}

func (l *Loader) V() *viper.Viper { return l.v }

func (l *Loader) Load(cfg any) error {
	if err := l.v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			// файл есть, но битый — это ошибка
			return fmt.Errorf("read config file: %w", err)
		}
	}

	if err := l.v.Unmarshal(cfg); err != nil {
		return fmt.Errorf("unmarshal config: %w", err)
	}
	return nil
}
