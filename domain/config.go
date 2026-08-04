package domain

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
)

type Loader struct {
	loaded bool
	mu     sync.Mutex
	log    *zerolog.Logger
}

var (
	instance *Loader
	once     sync.Once
)

func GetEnvLoader() *Loader {
	once.Do(func() {
		instance = &Loader{}
	})
	return instance
}

func (l *Loader) Load(log *zerolog.Logger) *Loader {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.log = log
	projectRoot, err := findProjectRoot()
	if err != nil {
		l.log.Fatal().Msgf("Failed to get current working directory: %v", err)
	}

	envPath := filepath.Join(projectRoot, ".env")

	if err := godotenv.Load(envPath); err != nil {
		l.log.Fatal().Msgf("load env file %q: %v", envPath, err)
	}

	l.loaded = true

	return l
}

type Config struct {
	MongoConfig *MongoConfig
}

func (l *Loader) LoadAllConfig() *Config {
	return &Config{
		MongoConfig: l.LoadMongoConfig(),
		// Load other configs here
	}
}

type MongoConfig struct {
	MongoURL string
}

func (l *Loader) LoadMongoConfig() *MongoConfig {
	l.log.Info().Msg("Load mongo config")
	return &MongoConfig{
		MongoURL: l.LoadEnv("MONGO_URL"),
	}
}

func (l *Loader) LoadEnv(key string) string {
	val, exists := os.LookupEnv(key)
	if !exists {
		l.log.Fatal().Msgf("key %s do not exist in env file", key)
	}
	return val
}

func findProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); !os.IsNotExist(err) {
			return dir, nil
		}
		parentDir := filepath.Dir(dir)
		if parentDir == dir {
			return "", fmt.Errorf("could not find project root")
		}
		dir = parentDir
	}
}
