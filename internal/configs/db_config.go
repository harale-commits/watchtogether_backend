package configs

import (
	"database/sql"
	"fmt"
	"os"
)

const envEmptyMessage = "database environment variable not set"

func getRequiredEnv(envName string) string {

	value := os.Getenv(envName)

	if value == "" {
		panic(fmt.Sprintf("%s %s", envEmptyMessage, envName))
	}
	return value
}

func InitDB() {

	host := getRequiredEnv("WATCHTOGETHER_DB_HOST")
	port := getRequiredEnv("WATCHTOGETHER_DB_PORT")
	password := getRequiredEnv("WATCHTOGETHER_DB_PASSWORD")
	dbName := getRequiredEnv("WATCHTOGETHER_DB_NAME")
	userName := getRequiredEnv("WATCHTOGETHER_DB_USERNAME")
	sslMode := getRequiredEnv("WATCHTOGETHER_DB_SSL_MODE")

	connectionString := fmt.Sprintf("host=%s port=%s user=%s dbname=%s sslmode=%s password=%s", host, port, userName, dbName, sslMode, password)

	sql.Open("postgres", connectionString)

}
