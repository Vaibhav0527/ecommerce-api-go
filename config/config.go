package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var config *Config

type context_key string

type DBConfig struct {
	Host          string
	Port          int
	Name          string
	User          string
	Password      string
	EnableSSLMODE bool
}

type Config struct {
	Version      string
	ServiceName  string
	HttpPort     int
	JwtSecretKey string
	Auth_ctx_key context_key
	DB           *DBConfig
}

func loadConfig() {
	// initialize env loading (optional when env vars are already set)
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Printf("Warning: error loading .env file: %v", err)
	}

	// version
	version := os.Getenv("VERSION")
	if version == "" {
		log.Fatal("version is required")
	}

	// serviceName
	serviceName := os.Getenv("SERVICE_NAME")
	if serviceName == "" {
		log.Fatal("service Name is required")
	}

	// HTTP_PORT
	httpPort := os.Getenv("HTTP_PORT")
	if httpPort == "" {
		log.Fatal("HTTP PORT is required")
	}

	// converting http port string to int
	httpInt, err := strconv.Atoi(httpPort)
	if err != nil {
		log.Fatalf("Error converting string to int: %v", err)
		os.Exit(1)
	}

	// JWT_SECRET_KEY (with fallback for legacy JWT_SECTER_KEY)
	jwtSecretKey := os.Getenv("JWT_SECRET_KEY")
	if jwtSecretKey == "" {
		jwtSecretKey = os.Getenv("JWT_SECTER_KEY")
	}
	if jwtSecretKey == "" {
		log.Fatal("JWT_SECRET_KEY is required")
	}

	// start DB config

	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		log.Fatal("DB HOST is required")
		os.Exit(1)
	}

	dbPort := os.Getenv("DB_PORT")
	if dbPort == "" {
		log.Fatal("DB PORT is required")
		os.Exit(1)
	}

	dbPrt, err := strconv.ParseInt(dbPort, 10, 64)
	if err != nil {
		fmt.Println("DB post must be a number")
		os.Exit(1)
	}

	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		log.Fatal("DB NAME is required")
		os.Exit(1)
	}

	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		log.Fatal("DB USER is required")
		os.Exit(1)
	}

	dbPassword := os.Getenv("DB_PASSWORD")
	if dbPassword == "" {
		log.Fatal("PASSWORD is required")
		os.Exit(1)
	}

	auth_ctx_key := os.Getenv("AUTH_CONTEXT_KEY")
	if auth_ctx_key == "" {
		log.Fatal("auth ctx key is required")
		os.Exit(1)
	}

	enableSslMode := os.Getenv("DB_ENABLE_SSL_MODE")
	enblSSMode, err := strconv.ParseBool(enableSslMode)
	if err != nil {
		fmt.Println("Invalid ssl mode value", err)
		os.Exit(1)
	}

	dbConfig := &DBConfig{
		Host:          dbHost,
		Port:          int(dbPrt),
		Name:          dbName,
		User:          dbUser,
		Password:      dbPassword,
		EnableSSLMODE: enblSSMode,
	}

	config = &Config{
		Version:      version,
		ServiceName:  serviceName,
		HttpPort:     httpInt,
		JwtSecretKey: jwtSecretKey,
		Auth_ctx_key: context_key(auth_ctx_key),
		DB:           dbConfig,
	}

}

func GetConfig() *Config {

	if config == nil {
		loadConfig()
	}

	return config
}
