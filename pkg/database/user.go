package database

import (
    "database/sql"
    "errors"
    "golang.org/x/crypto/bcrypt"
)

type Usuario struct {
    ID       int    `json:"id"`
    Nombre   string `json:"nombre"`
    Email    string `json:"email"`
    Password string `json:"-"` // No se expone en JSON
}

// CreateUser registra un nuevo usuario en la base de datos
func CreateUser(nombre, email, password string) error {
    // Hash de la contraseña
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return err
    }

    // Insertar usuario en la base de datos
    query := `INSERT INTO usuarios (nombre, email, password_hash) VALUES ($1, $2, $3)`
    _, err = DB.Exec(query, nombre, email, string(hashedPassword))
    return err
}

// AuthenticateUser autentica un usuario con email y contraseña
func AuthenticateUser(email, password string) (*Usuario, error) {
    var user Usuario
    var hashedPassword string

    query := `SELECT id, nombre, email, password_hash FROM usuarios WHERE email = $1`
    err := DB.QueryRow(query, email).Scan(&user.ID, &user.Nombre, &user.Email, &hashedPassword)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, errors.New("credenciales inválidas")
        }
        return nil, err
    }

    // Verificar la contraseña
    err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
    if err != nil {
        return nil, errors.New("credenciales inválidas")
    }

    return &user, nil
}

// GetUserByEmail obtiene un usuario por email
func GetUserByEmail(email string) (*Usuario, error) {
    var user Usuario
    var hashedPassword string

    query := `SELECT id, nombre, email, password_hash FROM usuarios WHERE email = $1`
    err := DB.QueryRow(query, email).Scan(&user.ID, &user.Nombre, &user.Email, &hashedPassword)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, errors.New("usuario no encontrado")
        }
        return nil, err
    }

    return &user, nil
}

// GetUserByID obtiene un usuario por ID
func GetUserByID(id int) (*Usuario, error) {
    var user Usuario
    var hashedPassword string

    query := `SELECT id, nombre, email, password_hash FROM usuarios WHERE id = $1`
    err := DB.QueryRow(query, id).Scan(&user.ID, &user.Nombre, &user.Email, &hashedPassword)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, errors.New("usuario no encontrado")
        }
        return nil, err
    }

    return &user, nil
}