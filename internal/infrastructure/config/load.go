package config

import (
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

const configPath = "PATH_CONFIG"

func Load[T any]() (*T, error) {
	const op = "config.Load"

	path := os.Getenv(configPath)

	if err := check(path); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	cfg := new(T)

	if err := cleanenv.ReadConfig(path, cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return cfg, nil
}

func check(path string) error {
	if path == "" {
		return fmt.Errorf("%s is not set", configPath)
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return fmt.Errorf("%s does not exist", path)
	}

	return nil
}

func MustLoad[T any]() *T {
	cfg, err := Load[T]()
	if err != nil {
		panic(err)
	}
	return cfg
}

func MustLoadWithDefault[T any](def string) *T {
	cfg, err := LoadWithDefault[T](def)
	if err != nil {
		panic(err)
	}
	return cfg
}

func LoadWithDefault[T any](def string) (*T, error) {
	const op = "config.Load"

	path := os.Getenv(configPath)

	if path == "" {
		path = def
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, fmt.Errorf("%s does not exist", path)
	}

	cfg := new(T)

	if err := cleanenv.ReadConfig(path, cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return cfg, nil
}
