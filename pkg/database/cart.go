package database

import (
    "database/sql"
    "fmt"
)

type CartItem struct {
    ProductoID int     `json:"producto_id"`
    Nombre     string  `json:"nombre"`
    Descripcion string `json:"descripcion"`
    Precio     float64 `json:"precio"`
    Imagen     string  `json:"imagen"`
    Cantidad   int     `json:"cantidad"`
}

// AddToCart agrega un producto al carrito de un usuario usando ID entero
func AddToCart(usuarioID, productoID int, cantidad int) error {
    query := `
        INSERT INTO carritos (usuario_id, producto_id, cantidad)
        VALUES ($1, $2, $3)
        ON CONFLICT (usuario_id, producto_id)
        DO UPDATE SET cantidad = carritos.cantidad + $3
    `
    _, err := DB.Exec(query, usuarioID, productoID, cantidad)
    return err
}

// AddToCartByStringID agrega un producto al carrito de un usuario usando ID string
func AddToCartByStringID(usuarioID int, productoStringID string, cantidad int) error {
    // Primero obtenemos el ID entero del producto basado en el string ID
    producto, err := GetProductByStringID(productoStringID)
    if err != nil || producto == nil {
        return fmt.Errorf("producto no encontrado: %s", productoStringID)
    }

    return AddToCart(usuarioID, producto.ID, cantidad)
}

// GetCartItems obtiene todos los items del carrito de un usuario
func GetCartItems(usuarioID int) ([]CartItem, error) {
    query := `
        SELECT p.id, p.nombre, p.descripcion, p.precio, p.imagen, c.cantidad
        FROM carritos c
        JOIN productos p ON c.producto_id = p.id
        WHERE c.usuario_id = $1
    `

    rows, err := DB.Query(query, usuarioID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var items []CartItem
    for rows.Next() {
        var item CartItem
        err := rows.Scan(&item.ProductoID, &item.Nombre, &item.Descripcion, &item.Precio, &item.Imagen, &item.Cantidad)
        if err != nil {
            return nil, err
        }
        items = append(items, item)
    }

    return items, nil
}

// UpdateCartItemQuantity actualiza la cantidad de un item en el carrito
func UpdateCartItemQuantity(usuarioID, productoID int, cantidad int) error {
    if cantidad <= 0 {
        return RemoveFromCart(usuarioID, productoID)
    }

    query := `UPDATE carritos SET cantidad = $1 WHERE usuario_id = $2 AND producto_id = $3`
    _, err := DB.Exec(query, cantidad, usuarioID, productoID)
    return err
}

// RemoveFromCart elimina un producto del carrito
func RemoveFromCart(usuarioID, productoID int) error {
    query := `DELETE FROM carritos WHERE usuario_id = $1 AND producto_id = $2`
    _, err := DB.Exec(query, usuarioID, productoID)
    return err
}

// ClearCart elimina todos los items del carrito de un usuario
func ClearCart(usuarioID int) error {
    query := `DELETE FROM carritos WHERE usuario_id = $1`
    _, err := DB.Exec(query, usuarioID)
    return err
}

// GetCartTotal obtiene el total del carrito de un usuario
func GetCartTotal(usuarioID int) (float64, error) {
    query := `
        SELECT SUM(p.precio * c.cantidad) as total
        FROM carritos c
        JOIN productos p ON c.producto_id = p.id
        WHERE c.usuario_id = $1
    `

    var total sql.NullFloat64
    err := DB.QueryRow(query, usuarioID).Scan(&total)
    if err != nil {
        return 0, err
    }

    if !total.Valid {
        return 0, nil
    }

    return total.Float64, nil
}