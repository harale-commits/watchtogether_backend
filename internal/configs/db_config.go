package configs

import (
	"database/sql"
	"fmt"
	"watchtogether/util"
)

func InitDB() {

	var module string = "database"

	host := util.GetRequiredEnv("WATCHTOGETHER_DB_HOST", true, "", module)
	port := util.GetRequiredEnv("WATCHTOGETHER_DB_PORT", false, "5432", module)
	password := util.GetRequiredEnv("WATCHTOGETHER_DB_PASSWORD", true, "", module)
	dbName := util.GetRequiredEnv("WATCHTOGETHER_DB_NAME", true, "", module)
	userName := util.GetRequiredEnv("WATCHTOGETHER_DB_USERNAME", true, "", module)
	sslMode := util.GetRequiredEnv("WATCHTOGETHER_DB_SSL_MODE", true, "", module)

	connectionString := fmt.Sprintf("host=%s port=%s user=%s dbname=%s sslmode=%s password=%s", host, port, userName, dbName, sslMode, password)
	sql.Open("postgres", connectionString)
}
