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
	mu     sync.RWMutex
	loaded bool
	log    *zerolog.Logger
}

var loader Loader

func GetEnvLoader() *Loader {
	return &loader
}

func (l *Loader) Load(log *zerolog.Logger) *Loader {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.loaded {
		return l
	}

	l.log = log
	projectRoot, err := findProjectRoot()
	if err != nil {
		l.logger().Fatal().Msgf("Failed to get current working directory: %v", err)
	}

	envPath := filepath.Join(projectRoot, ".env")

	if err := godotenv.Load(envPath); err != nil {
		l.logger().Fatal().Msgf("load env file %q: %v", envPath, err)
	}

	l.loaded = true
	return l
}

func (l *Loader) logger() *zerolog.Logger {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if l.log != nil {
		return l.log
	}
	nop := zerolog.Nop()
	return &nop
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
	l.logger().Info().Msg("Load mongo config")
	return &MongoConfig{
		MongoURL: l.LoadEnv("MONGO_URL"),
	}
}

func (l *Loader) LoadEnv(key string) string {
	val, exists := os.LookupEnv(key)
	if !exists {
		l.logger().Fatal().Msgf("key %s do not exist in env file", key)
	}
	return val
}

func findProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		_, err := os.Stat(filepath.Join(dir, "go.mod"))
		if err == nil {
			return dir, nil
		}
		if !os.IsNotExist(err) {
			return "", fmt.Errorf("stat go.mod in %s: %w", dir, err)
		}
		parentDir := filepath.Dir(dir)
		if parentDir == dir {
			return "", fmt.Errorf("could not find project root")
		}
		dir = parentDir
	}
}
