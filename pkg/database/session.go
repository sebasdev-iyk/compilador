package database

import (
    "database/sql"
    "fmt"
    "time"
)

// CreateSession crea una nueva sesión para un usuario
func CreateSession(usuarioID int) (string, error) {
    // Generar un ID de sesión único
    sessionID := fmt.Sprintf("%d_%d", usuarioID, time.Now().Unix())

    // Definir expiración (por ejemplo, 24 horas)
    expiresAt := time.Now().Add(24 * time.Hour)

    // Insertar la sesión en la base de datos
    query := `INSERT INTO sesiones (id, usuario_id, expires_at) VALUES ($1, $2, $3)`
    _, err := DB.Exec(query, sessionID, usuarioID, expiresAt)
    if err != nil {
        return "", err
    }

    return sessionID, nil
}

// ValidateSession verifica si una sesión es válida
func ValidateSession(sessionID string) (int, error) {
    var userID int
    var expiresAt time.Time

    query := `SELECT usuario_id, expires_at FROM sesiones WHERE id = $1`
    err := DB.QueryRow(query, sessionID).Scan(&userID, &expiresAt)
    if err != nil {
        if err == sql.ErrNoRows {
            return 0, fmt.Errorf("sesión no válida")
        }
        return 0, err
    }

    // Verificar si la sesión ha expirado
    if time.Now().After(expiresAt) {
        // Eliminar sesión expirada
        DeleteSession(sessionID)
        return 0, fmt.Errorf("sesión expirada")
    }

    return userID, nil
}

// DeleteSession elimina una sesión
func DeleteSession(sessionID string) error {
    query := `DELETE FROM sesiones WHERE id = $1`
    _, err := DB.Exec(query, sessionID)
    return err
}

// ClearExpiredSessions elimina todas las sesiones expiradas
func ClearExpiredSessions() error {
    query := `DELETE FROM sesiones WHERE expires_at < $1`
    _, err := DB.Exec(query, time.Now())
    return err
}