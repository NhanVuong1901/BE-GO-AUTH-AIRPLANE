package config

import (
	"fmt"
	"os"
)

var JwtSecret string
var Port string
var ANDROID_CONNECTED_API string

var DBHost string
var DBPort string
var DBUser string
var DBPassword string
var DBName string
var DBCharset string
var DBParseTime string
var DBLoc string

var SeedAdminEmail string
var SeedAdminPassword string
var SeedAdminName string

func LoadConfig() {
	JwtSecret = os.Getenv("JWT_SECRET")
	Port = os.Getenv("PORT")
	ANDROID_CONNECTED_API = os.Getenv("ANDROID_CONNECTED_API")

	DBHost = getEnv("DB_HOST", "127.0.0.1")
	DBPort = getEnv("DB_PORT", "3306")
	DBUser = getEnv("DB_USER", "root")
	DBPassword = getEnv("DB_PASSWORD", "")
	DBName = getEnv("DB_NAME", "airplane_booking")
	DBCharset = getEnv("DB_CHARSET", "utf8mb4")
	DBParseTime = getEnv("DB_PARSE_TIME", "True")
	DBLoc = getEnv("DB_LOC", "Local")

	SeedAdminEmail = getEnv("SEED_ADMIN_EMAIL", "")
	SeedAdminPassword = getEnv("SEED_ADMIN_PASSWORD", "")
	SeedAdminName = getEnv("SEED_ADMIN_NAME", "Admin")
}

func MySQLDSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=%s&loc=%s",
		DBUser,
		DBPassword,
		DBHost,
		DBPort,
		DBName,
		DBCharset,
		DBParseTime,
		DBLoc,
	)
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
