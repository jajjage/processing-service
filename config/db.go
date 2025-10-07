package config

import (
	"fmt"
)

func DbConfiguration() string {
	// Use the global config instance instead of viper directly
	c := GetConfig()

	dbName := c.GetString("DB_NAME")
	dbUser := c.GetString("DB_USER")
	dbPassword := c.GetString("DB_PASSWORD")
	dbHost := c.GetString("DB_HOST")
	dbPort := c.GetString("DB_PORT")
	dbSslMode := c.GetString("DB_SSL_MODE")

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		dbHost, dbUser, dbPassword, dbName, dbPort, dbSslMode,
	)

	return dsn
}
