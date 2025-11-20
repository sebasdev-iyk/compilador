package database

import (
    "database/sql"
)

type Producto struct {
    ID          int     `json:"id"`
    StringID    string  `json:"string_id"`
    Nombre      string  `json:"nombre"`
    Descripcion string  `json:"descripcion"`
    Precio      float64 `json:"precio"`
    Imagen      string  `json:"imagen"`
    Stock       int     `json:"stock"`
    Categoria   string  `json:"categoria"`
}

// GetProductByID obtiene un producto por su ID (integer)
func GetProductByID(id int) (*Producto, error) {
    var producto Producto

    query := `SELECT id, string_id, nombre, descripcion, precio, imagen, stock, categoria FROM productos WHERE id = $1`
    err := DB.QueryRow(query, id).Scan(&producto.ID, &producto.StringID, &producto.Nombre, &producto.Descripcion, &producto.Precio, &producto.Imagen, &producto.Stock, &producto.Categoria)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, nil
        }
        return nil, err
    }

    return &producto, nil
}

// GetProductByStringID obtiene un producto por su ID string
func GetProductByStringID(id string) (*Producto, error) {
    var producto Producto

    query := `SELECT id, string_id, nombre, descripcion, precio, imagen, stock, categoria FROM productos WHERE string_id = $1`
    err := DB.QueryRow(query, id).Scan(&producto.ID, &producto.StringID, &producto.Nombre, &producto.Descripcion, &producto.Precio, &producto.Imagen, &producto.Stock, &producto.Categoria)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, nil
        }
        return nil, err
    }

    return &producto, nil
}

// GetProducts obtiene todos los productos
func GetProducts() ([]Producto, error) {
    query := `SELECT id, string_id, nombre, descripcion, precio, imagen, stock, categoria FROM productos`

    rows, err := DB.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var productos []Producto
    for rows.Next() {
        var producto Producto
        err := rows.Scan(&producto.ID, &producto.StringID, &producto.Nombre, &producto.Descripcion, &producto.Precio, &producto.Imagen, &producto.Stock, &producto.Categoria)
        if err != nil {
            return nil, err
        }
        productos = append(productos, producto)
    }

    return productos, nil
}

// GetProductsByCategory obtiene productos por categoría
func GetProductsByCategory(categoria string) ([]Producto, error) {
    query := `SELECT id, string_id, nombre, descripcion, precio, imagen, stock, categoria FROM productos WHERE categoria = $1`

    rows, err := DB.Query(query, categoria)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var productos []Producto
    for rows.Next() {
        var producto Producto
        err := rows.Scan(&producto.ID, &producto.StringID, &producto.Nombre, &producto.Descripcion, &producto.Precio, &producto.Imagen, &producto.Stock, &producto.Categoria)
        if err != nil {
            return nil, err
        }
        productos = append(productos, producto)
    }

    return productos, nil
}