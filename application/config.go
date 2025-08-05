package application

import (
	"encoding/json"
	"os"
)

type Config struct {
	Server   ServerCfg   `json:"server"`
	Postgres PostgresCfg `json:"postgres"`
}

type ServerCfg struct {
	ServerAddress int    `json:"server_address"`
	WriteTimeout  string `json:"write_timeout"`
	ReadTimeout   string `json:"read_timeout"`
}

type PostgresCfg struct {
	DSN      string `json:"dsn"`
	PoolSize int    `json:"pool_size"`
	Encoding string `json:"encoding"`
}

func LoadConfig(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, err
	}
	defer file.Close()

	var cfg Config
	if err := json.NewDecoder(file).Decode(&cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}
