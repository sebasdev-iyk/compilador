package database

import (
    "database/sql"
    "fmt"
    "os"

    "github.com/joho/godotenv"
    _ "github.com/lib/pq"
)

var DB *sql.DB

// InitDB inicializa la conexión a la base de datos
func InitDB() error {
    // Cargar variables de entorno desde .env
    godotenv.Load()

    // Conectar a PostgreSQL
    connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
        getEnv("DB_HOST", "localhost"),
        getEnv("DB_PORT", "5432"),
        getEnv("DB_USER", "storescript"),
        getEnv("DB_PASSWORD", "storescript"),
        getEnv("DB_NAME", "storescript"),
        getEnv("DB_SSL_MODE", "disable"))

    db, err := sql.Open("postgres", connStr)
    if err != nil {
        return err
    }

    // Verificar conexión
    if err = db.Ping(); err != nil {
        return err
    }

    DB = db
    return nil
}

// CloseDB cierra la conexión a la base de datos
func CloseDB() {
    if DB != nil {
        DB.Close()
    }
}

// getEnv obtiene una variable de entorno o devuelve un valor por defecto
func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}