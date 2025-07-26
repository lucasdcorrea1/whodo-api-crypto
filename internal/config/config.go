package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	DatabaseURL   string
	JwtSecret     string
	JwtIssuer     string
	JwtAudience   string
	JwtValidator  string
}

// Load carrega variáveis de ambiente de um arquivo .env (se existir) e faz validações básicas.
func Load() *Config {
	// carrega .env na raiz do projeto (não falha se não existir)
	_ = godotenv.Load()

	port := getEnv("PORT", "8051")
	dsn := getEnv("DB_DSN", os.Getenv("DATABASE_URL"))
	secret := getEnv("JWT_SECRET", "")
	issuer := getEnv("JWT_ISSUER", "")
	audience := getEnv("JWT_AUDIENCE", "")
	validator := getEnv("JWT_API_VALIDATOR_URL", "")

	if dsn == "" {
		log.Fatal("DB_DSN ou DATABASE_URL não definida")
	}
	if secret == "" {
		log.Fatal("JWT_SECRET não definida")
	}
	if issuer == "" {
		log.Fatal("JWT_ISSUER não definida")
	}
	if audience == "" {
		log.Fatal("JWT_AUDIENCE não definida")
	}
	// jwtValidator pode ficar vazio se você não for usar validação externa

	return &Config{
		Port:         port,
		DatabaseURL:  dsn,
		JwtSecret:    secret,
		JwtIssuer:    issuer,
		JwtAudience:  audience,
		JwtValidator: validator,
	}
}

// ConnectString retorna a DSN de conexão ao banco (MySQL).
func (c *Config) ConnectString() string {
	return c.DatabaseURL
}

// getEnv retorna o valor da variável de ambiente ou, se não existir, o default.
func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
