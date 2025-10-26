package config

import (
	"encoding/json"
	"errors"
	"os"
	"time"
)

type Config struct {
	Address      string        `json:"address"`
	Difficulty   int           `json:"difficulty"`
	TTL          time.Duration `json:"ttl"`
	ReadTimeout  time.Duration `json:"read_timeout"`
	WriteTimeout time.Duration `json:"write_timeout"`
}

func (c *Config) Validate() error {
	if c.Address == "" {
		return errors.New("address is required")
	}
	if c.Difficulty <= 0 || c.Difficulty > 225 {
		return errors.New("difficulty must be greater than 0 and less than 225")
	}
	if c.TTL <= 0 {
		return errors.New("ttl must be greater than 0")
	}
	if c.ReadTimeout <= 0 {
		return errors.New("read timeout must be greater than 0")
	}
	if c.WriteTimeout <= 0 {
		return errors.New("write timeout must be greater than 0")
	}
	return nil
}

type configJSON struct {
	Address      string `json:"address"`
	Difficulty   int    `json:"difficulty"`
	TTL          string `json:"ttl"`
	ReadTimeout  string `json:"read_timeout"`
	WriteTimeout string `json:"write_timeout"`
}

func (c *Config) UnmarshalJSON(data []byte) error {
	var jsonData configJSON
	if err := json.Unmarshal(data, &jsonData); err != nil {
		return err
	}

	ttl, err := time.ParseDuration(jsonData.TTL)
	if err != nil {
		return err
	}

	readTimeout, err := time.ParseDuration(jsonData.ReadTimeout)
	if err != nil {
		return err
	}

	writeTimeout, err := time.ParseDuration(jsonData.WriteTimeout)
	if err != nil {
		return err
	}

	c.Address = jsonData.Address
	c.Difficulty = jsonData.Difficulty
	c.TTL = ttl
	c.ReadTimeout = readTimeout
	c.WriteTimeout = writeTimeout

	return nil
}

func Load(path string) (*Config, error) {
	var conf Config
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(file, &conf)
	if err != nil {
		return nil, err
	}
	if err := conf.Validate(); err != nil {
		return nil, err
	}
	return &conf, nil
}
