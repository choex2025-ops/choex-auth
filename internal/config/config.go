package config

import "os"

type Config struct {
	GRPCPort, DBHost, DBPort, DBUser, DBPassword, DBName, JWTSecret string
}

func Load() *Config {
	return &Config{
		GRPCPort:   getEnv("GRPC_PORT", "9001"),
		DBHost:     getEnv("DB_HOST", "localhost"), DBPort: getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"), DBPassword: getEnv("DB_PASSWORD", "choex2025"),
		DBName:     getEnv("DB_NAME", "choex_auth"), JWTSecret: getEnv("JWT_SECRET", "dev-secret"),
	}
}

func (c *Config) DSN() string {
	return c.DBUser + ":" + c.DBPassword + "@tcp(" + c.DBHost + ":" + c.DBPort + ")/" + c.DBName + "?charset=utf8mb4&parseTime=True"
}

func getEnv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
