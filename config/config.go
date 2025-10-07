package config

import (
	"log"
	"os"

	"github.com/spf13/viper"
)

var config *viper.Viper

// Init is an exported method that takes the environment starts the viper
// (external lib) and returns the configuration struct.
func Init(env string) {
	config = viper.New()

	// Set config type to handle environment variables
	config.SetConfigType("env")

	// Enable reading from environment variables
	config.AutomaticEnv()

	config.SetDefault("DB_PORT", "5432")
	config.SetDefault("REDIS_HOST", "redis")
	config.SetDefault("REDIS_PORT", "6379")
	config.SetDefault("REDIS_PASSWORD", "")
	config.SetDefault("REDIS_DB", "0")
	config.SetDefault("REDIS_STREAM", "submission_tasks")

	if _, err := os.Stat(".env"); err == nil {
		config.SetConfigFile(".env")

		err = config.ReadInConfig()
		if err != nil {
			log.Printf("Warning: error reading .env file: %v", err)
		}
	}

	// Then load the specific environment file or .env
	var envFile string
	if env != "" {
		// Try environment-specific file first (e.g., .env.development, .env.production)
		envFile = ".env." + env
		if _, err := os.Stat(envFile); os.IsNotExist(err) {
			// Fallback to .env if environment-specific file doesn't exist
			envFile = ".env"
		}
	} else {
		envFile = ".env"
	}

	if _, err := os.Stat(envFile); err == nil {
		envConfig := viper.New()
		envConfig.SetConfigType("env")
		envConfig.SetConfigFile(envFile)

		err = envConfig.ReadInConfig()
		if err != nil {
			log.Printf("Warning: error reading %s file: %v", envFile, err)
		} else {
			// Merge the environment-specific config
			if err := config.MergeConfigMap(envConfig.AllSettings()); err != nil {
				log.Printf("Warning: error merging config map: %v", err)
			}
		}
	}

	log.Printf("Configuration loaded from: .env (defaults) and %s", envFile)
}

// Alternative Init function if you want to be more explicit about file locations
func InitWithPaths(defaultPath, envPath string) {
	var err error

	config = viper.New()
	config.SetConfigType("env")
	config.AutomaticEnv()

	// Load default configuration
	if defaultPath != "" && fileExists(defaultPath) {
		config.SetConfigFile(defaultPath)

		err = config.ReadInConfig()
		if err != nil {
			log.Printf("Warning: error reading default config file %s: %v", defaultPath, err)
		}
	}

	// Load environment-specific configuration
	if envPath != "" && fileExists(envPath) {
		envConfig := viper.New()
		envConfig.SetConfigType("env")
		envConfig.SetConfigFile(envPath)

		err = envConfig.ReadInConfig()
		if err != nil {
			log.Printf("Warning: error reading env config file %s: %v", envPath, err)
		} else {
			if err := config.MergeConfigMap(envConfig.AllSettings()); err != nil {
				log.Printf("Warning: error merging config map: %v", err)
			}
		}
	}
}

func fileExists(filename string) bool {
	_, err := os.Stat(filename)
	return !os.IsNotExist(err)
}

func GetConfig() *viper.Viper {
	return config
}
