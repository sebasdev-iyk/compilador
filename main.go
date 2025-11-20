package main

import (
	"archive/zip"
	"bytes"
	"compiladordeep/regresar/internal/types"
	"compiladordeep/regresar/pkg/database" // Añadir esta importación
	"compiladordeep/regresar/pkg/generator"
	"compiladordeep/regresar/pkg/parser"
	"compiladordeep/regresar/pkg/store"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Nuevas estructuras para el servidor web
type WebResponse struct {
	HTML  string `json:"html"`
	Error string `json:"error"`
}

// examplesHandler devuelve el contenido de archivos de ejemplo .str según el tipo solicitado
func examplesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	exampleType := r.URL.Query().Get("type")
	if exampleType == "" {
		http.Error(w, "Parámetro 'type' requerido", http.StatusBadRequest)
		return
	}

	// Mapear tipos válidos a archivos
	filename := ""
	switch exampleType {
	case "fastfood":
		filename = "fastfood.str"
	case "clothing":
		filename = "clothing.str"
	case "tech":
		filename = "tech.str"
	case "supermarket":
		filename = "supermarket.str"
	default:
		http.Error(w, "Tipo de ejemplo no válido", http.StatusBadRequest)
		return
	}

	path := filepath.Join("examples", filename)
	data, err := ioutil.ReadFile(path)
	if err != nil {
		http.Error(w, "No se pudo leer el ejemplo solicitado", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write(data)
}

type CompileError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	Line    int    `json:"line,omitempty"`
}

type CompileResponse struct {
	Success bool           `json:"success"`
	HTML    string         `json:"html,omitempty"`
	Errors  []CompileError `json:"errors,omitempty"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type UserResponse struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type CartAddRequest struct {
	ProductoID string `json:"producto_id"`
	Cantidad   int    `json:"cantidad"`
}

type CartUpdateRequest struct {
	ProductoID string `json:"producto_id"`
	Cantidad   int    `json:"cantidad"`
}

type CartRemoveRequest struct {
	ProductoID string `json:"producto_id"`
}

func main() {
	dbInitSuccess := false
	// Inicializar base de datos
	if err := database.InitDB(); err != nil {
		fmt.Printf("ADVERTENCIA: Error al inicializar base de datos: %v\n", err)
		// Continuar sin DB para pruebas
	} else {
		dbInitSuccess = true
		defer database.CloseDB()
	}

	// Crear tablas si no existen
	if dbInitSuccess {
		if err := createTables(); err != nil {
			fmt.Printf("ADVERTENCIA: Error al crear tablas: %v\n", err)
		}
	}

	// Inicializar productos de ejemplo si no existen
	if dbInitSuccess {
		initializeExampleProducts()
	}

	// Crear directorios necesarios
	os.MkdirAll("static", 0755)
	os.MkdirAll("templates", 0755)
	os.MkdirAll("examples", 0755)
	os.MkdirAll("static/imgs", 0755)

	// Configurar servidor web para puerto 8030
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/compile", compileHandler)
	http.HandleFunc("/store", storeHandler)
	http.HandleFunc("/cart", cartHandler)
	http.HandleFunc("/checkout", checkoutPageHandler)
	http.HandleFunc("/examples", examplesHandler)

	// Nuevos endpoints de autenticación
	http.HandleFunc("/api/login", loginHandler)
	http.HandleFunc("/api/register", registerHandler)
	http.HandleFunc("/api/logout", logoutHandler)
	http.HandleFunc("/api/me", meHandler)

	// Nuevos endpoints de carrito
	http.HandleFunc("/api/cart/add", cartAddHandler)
	http.HandleFunc("/api/cart/update", cartUpdateHandler)
	http.HandleFunc("/api/cart/remove", cartRemoveHandler)
	http.HandleFunc("/api/cart", cartGetHandler)
	http.HandleFunc("/api/checkout", checkoutHandler)

	// Endpoints para gestión de assets (imágenes)
	http.HandleFunc("/api/assets", listAssetsHandler)
	http.HandleFunc("/api/assets/upload", uploadAssetHandler)

	// Endpoint para el asistente de IA
	http.HandleFunc("/api/ai", aiHandler)

	// Endpoint para descargar ZIP con archivos separados
	http.HandleFunc("/api/download-zip", downloadZipHandler)

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	fmt.Println("Servidor iniciado en http://localhost:8030")
	fmt.Println("Editor en http://localhost:8030/")
	fmt.Println("Tienda en http://localhost:8030/store")
	fmt.Println("Abre tu navegador y visita http://localhost:8030")

	err := http.ListenAndServe(":8030", nil)
	if err != nil {
		fmt.Printf("Error al iniciar servidor: %v\n", err)
	}
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, "Datos inválidos", http.StatusBadRequest)
		return
	}

	user, err := database.AuthenticateUser(req.Email, req.Password)
	if err != nil {
		respondWithError(w, "Credenciales inválidas", http.StatusUnauthorized)
		return
	}

	// Crear sesión
	sessionID, err := database.CreateSession(user.ID)
	if err != nil {
		respondWithError(w, "Error al crear sesión", http.StatusInternalServerError)
		return
	}

	// Establecer cookie de sesión
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		MaxAge:   86400, // 24 horas
		HttpOnly: true,
		Secure:   false, // Cambiar a true en producción con HTTPS
	})

	respondWithSuccess(w, UserResponse{
		ID:    user.ID,
		Name:  user.Nombre,
		Email: user.Email,
	}, "Inicio de sesión exitoso")
}

func respondWithError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(APIResponse{
		Success: false,
		Message: message,
	})
}

func respondWithSuccess(w http.ResponseWriter, data interface{}, message string) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, "Datos inválidos", http.StatusBadRequest)
		return
	}

	// Verificar si el email ya existe
	_, err := database.GetUserByEmail(req.Email)
	if err == nil {
		respondWithError(w, "El email ya está registrado", http.StatusBadRequest)
		return
	}

	// Crear usuario
	err = database.CreateUser(req.Name, req.Email, req.Password)
	if err != nil {
		respondWithError(w, "Error al crear usuario", http.StatusInternalServerError)
		return
	}

	// Autenticar al nuevo usuario
	user, err := database.AuthenticateUser(req.Email, req.Password)
	if err != nil {
		respondWithError(w, "Error de autenticación", http.StatusInternalServerError)
		return
	}

	// Crear sesión
	sessionID, err := database.CreateSession(user.ID)
	if err != nil {
		respondWithError(w, "Error al crear sesión", http.StatusInternalServerError)
		return
	}

	// Establecer cookie de sesión
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		MaxAge:   86400, // 24 horas
		HttpOnly: true,
		Secure:   false, // Cambiar a true en producción con HTTPS
	})

	respondWithSuccess(w, UserResponse{
		ID:    user.ID,
		Name:  user.Nombre,
		Email: user.Email,
	}, "Registro exitoso")
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Obtener cookie de sesión
	cookie, err := r.Cookie("session_id")
	if err == nil {
		// Eliminar la sesión de la base de datos
		database.DeleteSession(cookie.Value)
	}

	// Eliminar cookie de sesión
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   false,
	})

	respondWithSuccess(w, nil, "Cierre de sesión exitoso")
}

func meHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Obtener cookie de sesión
	cookie, err := r.Cookie("session_id")
	if err != nil {
		respondWithError(w, "No autenticado", http.StatusUnauthorized)
		return
	}

	// Validar sesión
	userID, err := database.ValidateSession(cookie.Value)
	if err != nil {
		http.SetCookie(w, &http.Cookie{
			Name:     "session_id",
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: true,
			Secure:   false,
		})
		respondWithError(w, "Sesión inválida o expirada", http.StatusUnauthorized)
		return
	}

	// Obtener datos del usuario
	user, err := database.GetUserByID(userID)
	if err != nil {
		respondWithError(w, "Usuario no encontrado", http.StatusNotFound)
		return
	}

	respondWithSuccess(w, UserResponse{
		ID:    user.ID,
		Name:  user.Nombre,
		Email: user.Email,
	}, "Datos de usuario obtenidos")
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Error al cargar la plantilla: "+err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, nil)
}

func compileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		respondWithCompileError(w, []CompileError{{Type: "sistema", Message: "Método no permitido"}})
		return
	}

	code := r.FormValue("code")
	if code == "" {
		respondWithCompileError(w, []CompileError{{Type: "advertencia", Message: "No se proporcionó código"}})
		return
	}

	// Usar el parser existente
	p := parser.NewParser(code) // Directamente usar el código proporcionado

	// Ejecutar análisis léxico
	if !p.Lexer.AnalisisLexico() {
		respondWithCompileError(w, []CompileError{{Type: "léxico", Message: "Error en análisis léxico. Verifica caracteres inválidos"}})
		return
	}

	// Ejecutar análisis sintáctico
	if !p.AnalisisSintactico() {
		respondWithCompileError(w, []CompileError{{Type: "sintáctico", Message: "Error en análisis sintáctico. Verifica la estructura del código"}})
		return
	}

	// Procesar datos (ignorando errores semánticos para no bloquear la generación de HTML)
	// p.Parse() llena la estructura de tienda aunque reporte errores internos.
	_ = p.Parse()

	tiendaData := p.GetTienda()

	// Almacenar los datos en el StoreManager (thread-safe)
	store.SetTienda(tiendaData)

	// Persistir productos en la base de datos
	err := persistProductsToDatabase(tiendaData)
	if err != nil {
		fmt.Printf("Error al persistir productos en la base de datos: %v\n", err)
		// No fallar completamente si hay error de persistencia, solo mostrar advertencia
	}

	// Generar HTML en un buffer en lugar de archivo
	htmlStr, err := generator.GenerateHTML(tiendaData)
	if err != nil {
		respondWithCompileError(w, []CompileError{{Type: "generación", Message: "Error al generar HTML: " + err.Error()}})
		return
	}

	// Devolver el HTML generado
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(htmlStr))
}

// checkoutPageHandler muestra la página de checkout generada a partir de la tienda actual
func checkoutPageHandler(w http.ResponseWriter, r *http.Request) {
	// Obtener la tienda actual desde el StoreManager
	tiendaData, storeExiste := store.GetTienda()

	var tiendaFinal types.Tienda
	if storeExiste {
		// Usar la tienda compilada
		tiendaFinal = tiendaData
	} else {
		// Fallback a tienda de ejemplo si no hay compilación previa
		tiendaFinal = types.Tienda{
			Config: types.Config{
				Nombre: "Tienda de Ejemplo",
				Moneda: "USD",
				Idioma: "es",
			},
		}
	}

	// Generar HTML para checkout
	htmlStr, err := generator.GenerateCheckoutHTML(tiendaFinal)
	if err != nil {
		http.Error(w, "Error al generar HTML de checkout: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Devolver HTML
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(htmlStr))
}

func respondWithCompileError(w http.ResponseWriter, errors []CompileError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(CompileResponse{
		Success: false,
		Errors:  errors,
	})
}

// persistProductsToDatabase persiste los productos de la tienda actual a la base de datos
func persistProductsToDatabase(tiendaData types.Tienda) error {
	// Eliminar productos antiguos que sean de ejemplo o no estén en la tienda actual
	// Solo si hay productos definidos en la tienda compilada
	if len(tiendaData.Productos) > 0 {
		// Eliminar todos los productos actuales
		_, err := database.DB.Exec("DELETE FROM productos")
		if err != nil {
			return fmt.Errorf("error al eliminar productos existentes: %v", err)
		}

		// Insertar los nuevos productos de la tienda
		for id, producto := range tiendaData.Productos {
			query := `INSERT INTO productos (string_id, nombre, descripcion, precio, imagen, stock, categoria)
			          VALUES ($1, $2, $3, $4, $5, $6, $7)
			          ON CONFLICT (string_id)
			          DO UPDATE SET
			          nombre = EXCLUDED.nombre,
			          descripcion = EXCLUDED.descripcion,
			          precio = EXCLUDED.precio,
			          imagen = EXCLUDED.imagen,
			          stock = EXCLUDED.stock,
			          categoria = EXCLUDED.categoria`

			_, err := database.DB.Exec(query,
				id,
				producto.Nombre,
				producto.Descripcion,
				producto.Precio,
				producto.Imagen,
				producto.Stock,
				producto.Categoria)

			if err != nil {
				return fmt.Errorf("error al insertar producto '%s': %v", id, err)
			}
		}
	}

	return nil
}

// Handler for the shopping cart page
func cartHandler(w http.ResponseWriter, r *http.Request) {
	// Obtener la tienda actual
	tiendaData, storeExiste := store.GetTienda()

	var tiendaFinal types.Tienda
	if storeExiste {
		// Si hay una tienda compilada, usarla
		tiendaFinal = tiendaData
	} else {
		// Si no hay tienda compilada, usar datos de ejemplo
		tiendaFinal = types.Tienda{
			Config: types.Config{
				Nombre: "Tienda de Ejemplo",
				Moneda: "USD",
				Idioma: "es",
			},
			Tema: types.Tema{
				Colores: types.Colores{
					Primario:   "#3498db",
					Secundario: "#2ecc71",
					Fondo:      "#ecf0f1",
					Texto:      "#2c3e50",
					Titulos:    "#34495e",
				},
				Tipografia: types.Tipografia{
					Titulos: "sans_serif",
					Cuerpo:  "sans_serif",
				},
				Layout: types.Layout{
					Estructura: "grid_tres",
					Botones:    "redondeado",
					Alineacion: "centro",
				},
			},
			Categorias: make(map[string]types.Categoria),
			Productos:  make(map[string]types.Producto),
		}

		// Agregar ejemplo de categoría y producto
		tiendaFinal.Categorias["electronicos"] = types.Categoria{
			ID:          "electronicos",
			Nombre:      "Electrónicos",
			Descripcion: "Productos electrónicos de última generación",
			SeoTitulo:   "Electrónicos | Tienda de Ejemplo",
			SeoTags:     []string{"electrónicos", "tecnología", "gadgets"},
		}

		tiendaFinal.Productos["smartphone"] = types.Producto{
			ID:          "smartphone",
			Nombre:      "Smartphone XYZ",
			Descripcion: "Teléfono inteligente con cámara de 48MP",
			Categoria:   "electronicos",
			Imagen:      "https://via.placeholder.com/300x200/3498db/ffffff?text=Smartphone",
			Precio:      299.99,
			Stock:       50,
			SeoTitulo:   "Smartphone XYZ | Tienda de Ejemplo",
			SeoTags:     []string{"smartphone", "teléfono", "tecnología"},
		}
	}

	// Generar HTML para el carrito
	htmlStr, err := generator.GenerateCartHTML(tiendaFinal)
	if err != nil {
		http.Error(w, "Error al generar HTML del carrito: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Devolver el HTML generado
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(htmlStr))
}

// Handler para mostrar la tienda compilada actual
func storeHandler(w http.ResponseWriter, r *http.Request) {
	// Usar la tienda compilada si existe (thread-safe access)
	tiendaData, storeExiste := store.GetTienda()

	var tiendaFinal types.Tienda
	if storeExiste {
		// Si ya hay una tienda compilada, usarla
		tiendaFinal = tiendaData
	} else {
		// Si no hay tienda compilada, usar datos de ejemplo
		tiendaFinal = types.Tienda{
			Config: types.Config{
				Nombre: "Tienda de Ejemplo",
				Moneda: "USD",
				Idioma: "es",
			},
			Tema: types.Tema{
				Colores: types.Colores{
					Primario:   "#3498db",
					Secundario: "#2ecc71",
					Fondo:      "#ecf0f1",
					Texto:      "#2c3e50",
					Titulos:    "#34495e",
				},
				Tipografia: types.Tipografia{
					Titulos: "sans_serif",
					Cuerpo:  "sans_serif",
				},
				Layout: types.Layout{
					Estructura: "grid_tres",
					Botones:    "redondeado",
					Alineacion: "centro",
				},
			},
			Categorias: make(map[string]types.Categoria),
			Productos:  make(map[string]types.Producto),
		}

		// Agregar ejemplo de categoría y producto
		tiendaFinal.Categorias["electronicos"] = types.Categoria{
			ID:          "electronicos",
			Nombre:      "Electrónicos",
			Descripcion: "Productos electrónicos de última generación",
			SeoTitulo:   "Electrónicos | Tienda de Ejemplo",
			SeoTags:     []string{"electrónicos", "tecnología", "gadgets"},
		}

		tiendaFinal.Productos["smartphone"] = types.Producto{
			ID:          "smartphone",
			Nombre:      "Smartphone XYZ",
			Descripcion: "Teléfono inteligente con cámara de 48MP",
			Categoria:   "electronicos",
			Imagen:      "https://via.placeholder.com/300x200/3498db/ffffff?text=Smartphone",
			Precio:      299.99,
			Stock:       50,
			SeoTitulo:   "Smartphone XYZ | Tienda de Ejemplo",
			SeoTags:     []string{"smartphone", "teléfono", "tecnología"},
		}

		// También agregar otros productos de ejemplo
		tiendaFinal.Productos["camiseta"] = types.Producto{
			ID:          "camiseta",
			Nombre:      "Camiseta Premium",
			Descripcion: "Camiseta de alta calidad con diseño moderno",
			Categoria:   "ropa",
			Imagen:      "https://via.placeholder.com/300x200/e74c3c/ffffff?text=Camiseta",
			Precio:      29.99,
			Stock:       100,
			SeoTitulo:   "Camiseta Premium | Tienda de Ejemplo",
			SeoTags:     []string{"camiseta", "ropa", "moda"},
		}

		tiendaFinal.Productos["laptop"] = types.Producto{
			ID:          "laptop",
			Nombre:      "Laptop ABC",
			Descripcion: "Laptop potente para trabajo y entretenimiento",
			Categoria:   "computadoras",
			Imagen:      "https://via.placeholder.com/300x200/9b59b6/ffffff?text=Laptop",
			Precio:      899.99,
			Stock:       25,
			SeoTitulo:   "Laptop ABC | Tienda de Ejemplo",
			SeoTags:     []string{"laptop", "computadora", "tecnología"},
		}

		// Persistir los productos de ejemplo en la base de datos
		err := persistProductsToDatabase(tiendaFinal)
		if err != nil {
			fmt.Printf("Error al persistir productos de ejemplo: %v\n", err)
		}
	}

	// Generar HTML para la tienda
	htmlStr, err := generator.GenerateHTML(tiendaFinal)
	if err != nil {
		http.Error(w, "Error al generar HTML: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Devolver el HTML generado
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(htmlStr))
}

// cartAddHandler handles adding products to the cart
func cartAddHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Verificar sesión
	cookie, err := r.Cookie("session_id")
	if err != nil {
		respondWithError(w, "No autenticado", http.StatusUnauthorized)
		return
	}

	userID, err := database.ValidateSession(cookie.Value)
	if err != nil {
		respondWithError(w, "Sesión inválida", http.StatusUnauthorized)
		return
	}

	var req CartAddRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, "Datos inválidos", http.StatusBadRequest)
		return
	}

	// Listar todos los productos disponibles en la base de datos para depuración
	productos, err := database.GetProducts()
	if err != nil {
		fmt.Printf("Error al obtener productos de la base de datos: %v\n", err)
	} else {
		fmt.Printf("Productos disponibles en la base de datos (%d):\n", len(productos))
		for _, p := range productos {
			fmt.Printf("  - ID: %d, StringID: %s, Nombre: %s, Stock: %d\n", p.ID, p.StringID, p.Nombre, p.Stock)
		}
	}

	// Verificar que el producto exista
	fmt.Printf("Buscando producto con StringID: %s\n", req.ProductoID)
	producto, err := database.GetProductByStringID(req.ProductoID)
	if err != nil {
		fmt.Printf("Error al buscar producto %s: %v\n", req.ProductoID, err)
		respondWithError(w, "Error al buscar producto: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if producto == nil {
		fmt.Printf("Producto no encontrado con StringID: %s\n", req.ProductoID)
		respondWithError(w, "Producto no encontrado", http.StatusNotFound)
		return
	}

	fmt.Printf("Producto encontrado en base de datos: ID=%d, StringID=%s, Nombre=%s, Stock=%d\n", producto.ID, producto.StringID, producto.Nombre, producto.Stock)

	// Verificar stock
	if req.Cantidad > producto.Stock {
		fmt.Printf("Cantidad solicitada (%d) excede stock disponible (%d)\n", req.Cantidad, producto.Stock)
		respondWithError(w, "Cantidad solicitada excede stock disponible", http.StatusBadRequest)
		return
	}

	// Agregar al carrito usando el ID entero para evitar búsqueda duplicada
	fmt.Printf("Agregando al carrito - UsuarioID: %d, ProductoID: %d, Cantidad: %d\n", userID, producto.ID, req.Cantidad)
	err = database.AddToCart(userID, producto.ID, req.Cantidad)
	if err != nil {
		fmt.Printf("Error al agregar al carrito: %v\n", err)
		respondWithError(w, "Error al agregar al carrito: "+err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Printf("Producto agregado exitosamente al carrito\n")

	// Obtener el carrito actualizado
	cartItems, err := database.GetCartItems(userID)
	if err != nil {
		respondWithError(w, "Error al obtener carrito", http.StatusInternalServerError)
		return
	}

	total, err := database.GetCartTotal(userID)
	if err != nil {
		respondWithError(w, "Error al calcular total", http.StatusInternalServerError)
		return
	}

	respondWithSuccess(w, map[string]interface{}{
		"items": cartItems,
		"total": total,
	}, "Producto agregado al carrito")
}

// cartUpdateHandler handles updating quantities in the cart
func cartUpdateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Verificar sesión
	cookie, err := r.Cookie("session_id")
	if err != nil {
		respondWithError(w, "No autenticado", http.StatusUnauthorized)
		return
	}

	userID, err := database.ValidateSession(cookie.Value)
	if err != nil {
		respondWithError(w, "Sesión inválida", http.StatusUnauthorized)
		return
	}

	var req CartUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, "Datos inválidos", http.StatusBadRequest)
		return
	}

	// Verificar que el producto exista
	producto, err := database.GetProductByStringID(req.ProductoID)
	if err != nil || producto == nil {
		respondWithError(w, "Producto no encontrado", http.StatusNotFound)
		return
	}

	// Verificar stock
	if req.Cantidad > producto.Stock {
		respondWithError(w, "Cantidad solicitada excede stock disponible", http.StatusBadRequest)
		return
	}

	// Actualizar cantidad en el carrito usando el ID entero
	err = database.UpdateCartItemQuantity(userID, producto.ID, req.Cantidad)
	if err != nil {
		respondWithError(w, "Error al actualizar carrito", http.StatusInternalServerError)
		return
	}

	// Obtener el carrito actualizado
	cartItems, err := database.GetCartItems(userID)
	if err != nil {
		respondWithError(w, "Error al obtener carrito", http.StatusInternalServerError)
		return
	}

	total, err := database.GetCartTotal(userID)
	if err != nil {
		respondWithError(w, "Error al calcular total", http.StatusInternalServerError)
		return
	}

	respondWithSuccess(w, map[string]interface{}{
		"items": cartItems,
		"total": total,
	}, "Carrito actualizado")
}

// cartRemoveHandler handles removing products from the cart
func cartRemoveHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Verificar sesión
	cookie, err := r.Cookie("session_id")
	if err != nil {
		respondWithError(w, "No autenticado", http.StatusUnauthorized)
		return
	}

	userID, err := database.ValidateSession(cookie.Value)
	if err != nil {
		respondWithError(w, "Sesión inválida", http.StatusUnauthorized)
		return
	}

	var req CartRemoveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, "Datos inválidos", http.StatusBadRequest)
		return
	}

	// Verificar que el producto exista
	producto, err := database.GetProductByStringID(req.ProductoID)
	if err != nil || producto == nil {
		respondWithError(w, "Producto no encontrado", http.StatusNotFound)
		return
	}

	// Eliminar del carrito usando el ID entero
	err = database.RemoveFromCart(userID, producto.ID)
	if err != nil {
		respondWithError(w, "Error al eliminar del carrito", http.StatusInternalServerError)
		return
	}

	// Obtener el carrito actualizado
	cartItems, err := database.GetCartItems(userID)
	if err != nil {
		respondWithError(w, "Error al obtener carrito", http.StatusInternalServerError)
		return
	}

	total, err := database.GetCartTotal(userID)
	if err != nil {
		respondWithError(w, "Error al calcular total", http.StatusInternalServerError)
		return
	}

	respondWithSuccess(w, map[string]interface{}{
		"items": cartItems,
		"total": total,
	}, "Producto eliminado del carrito")
}

// cartGetHandler handles getting the cart contents
func cartGetHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Verificar sesión
	cookie, err := r.Cookie("session_id")
	if err != nil {
		respondWithError(w, "No autenticado", http.StatusUnauthorized)
		return
	}

	userID, err := database.ValidateSession(cookie.Value)
	if err != nil {
		respondWithError(w, "Sesión inválida", http.StatusUnauthorized)
		return
	}

	// Obtener el carrito
	cartItems, err := database.GetCartItems(userID)
	if err != nil {
		respondWithError(w, "Error al obtener carrito", http.StatusInternalServerError)
		return
	}

	total, err := database.GetCartTotal(userID)
	if err != nil {
		respondWithError(w, "Error al calcular total", http.StatusInternalServerError)
		return
	}

	respondWithSuccess(w, map[string]interface{}{
		"items": cartItems,
		"total": total,
	}, "Carrito obtenido")
}

// checkoutHandler procesa el pago del carrito actual de un usuario autenticado
func checkoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Verificar sesión
	cookie, err := r.Cookie("session_id")
	if err != nil {
		respondWithError(w, "No autenticado", http.StatusUnauthorized)
		return
	}

	userID, err := database.ValidateSession(cookie.Value)
	if err != nil {
		respondWithError(w, "Sesión inválida", http.StatusUnauthorized)
		return
	}

	// Obtener items y total del carrito
	cartItems, err := database.GetCartItems(userID)
	if err != nil {
		respondWithError(w, "Error al obtener carrito", http.StatusInternalServerError)
		return
	}

	if len(cartItems) == 0 {
		respondWithError(w, "El carrito está vacío", http.StatusBadRequest)
		return
	}

	total, err := database.GetCartTotal(userID)
	if err != nil {
		respondWithError(w, "Error al calcular total", http.StatusInternalServerError)
		return
	}

	if total <= 0 {
		respondWithError(w, "No hay monto a cobrar", http.StatusBadRequest)
		return
	}

	// Simular procesamiento de pago
	// En una implementación real aquí se integraría con un gateway (Stripe, PayPal, etc.)

	// Limpiar carrito después de "pago" exitoso
	if err := database.ClearCart(userID); err != nil {
		respondWithError(w, "Error al limpiar carrito después del pago", http.StatusInternalServerError)
		return
	}

	respondWithSuccess(w, map[string]interface{}{
		"items": cartItems,
		"total": total,
	}, "Pago procesado exitosamente")
}

// AssetInfo representa un archivo estático disponible (por ejemplo, una imagen)
type AssetInfo struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// listAssetsHandler devuelve la lista de archivos en static/uploads
func listAssetsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	uploadsDir := filepath.Join("static", "imgs")
	if err := os.MkdirAll(uploadsDir, 0755); err != nil {
		http.Error(w, "No se pudo preparar el directorio de uploads", http.StatusInternalServerError)
		return
	}

	files, err := os.ReadDir(uploadsDir)
	if err != nil {
		http.Error(w, "Error al listar archivos", http.StatusInternalServerError)
		return
	}

	var assets []AssetInfo
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		name := f.Name()
		assets = append(assets, AssetInfo{
			Name: name,
			URL:  "/static/imgs/" + name,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Message: "Assets obtenidos",
		Data:    assets,
	})
}

// uploadAssetHandler permite subir un archivo a static/uploads
func uploadAssetHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Limitar tamaño razonable (por ejemplo 10MB)
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Error al procesar archivo subido", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "No se recibió archivo", http.StatusBadRequest)
		return
	}
	defer file.Close()

	uploadsDir := filepath.Join("static", "uploads")
	if err := os.MkdirAll(uploadsDir, 0755); err != nil {
		http.Error(w, "No se pudo preparar el directorio de uploads", http.StatusInternalServerError)
		return
	}

	// Generar nombre de archivo único conservando el nombre original como parte
	timestamp := time.Now().UnixNano()
	baseName := filepath.Base(header.Filename)
	fileName := fmt.Sprintf("%d_%s", timestamp, baseName)
	filePath := filepath.Join(uploadsDir, fileName)

	out, err := os.Create(filePath)
	if err != nil {
		http.Error(w, "No se pudo guardar el archivo", http.StatusInternalServerError)
		return
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		http.Error(w, "Error al guardar el archivo", http.StatusInternalServerError)
		return
	}

	assetURL := "/static/imgs/" + fileName
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Message: "Archivo subido correctamente",
		Data: AssetInfo{
			Name: fileName,
			URL:  assetURL,
		},
	})
}

// createTables crea las tablas necesarias en la base de datos si no existen
func createTables() error {
	// Crear tabla de usuarios
	_, err := database.DB.Exec(`
		CREATE TABLE IF NOT EXISTS usuarios (
			id SERIAL PRIMARY KEY,
			nombre VARCHAR(255) NOT NULL,
			email VARCHAR(255) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`)
	if err != nil {
		return fmt.Errorf("error al crear tabla usuarios: %v", err)
	}

	// Crear tabla de sesiones
	_, err = database.DB.Exec(`
		CREATE TABLE IF NOT EXISTS sesiones (
			id VARCHAR(255) PRIMARY KEY,
			usuario_id INTEGER REFERENCES usuarios(id) ON DELETE CASCADE,
			expires_at TIMESTAMP NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`)
	if err != nil {
		return fmt.Errorf("error al crear tabla sesiones: %v", err)
	}

	// Crear tabla de productos
	_, err = database.DB.Exec(`
		CREATE TABLE IF NOT EXISTS productos (
			id SERIAL PRIMARY KEY,
			string_id VARCHAR(255) UNIQUE NOT NULL,
			nombre VARCHAR(255) NOT NULL,
			descripcion TEXT,
			precio DECIMAL(10, 2) NOT NULL,
			imagen VARCHAR(500),
			stock INTEGER DEFAULT 0,
			categoria VARCHAR(255),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`)
	if err != nil {
		return fmt.Errorf("error al crear tabla productos: %v", err)
	}

	// Crear tabla del carrito
	_, err = database.DB.Exec(`
		CREATE TABLE IF NOT EXISTS carritos (
			id SERIAL PRIMARY KEY,
			usuario_id INTEGER REFERENCES usuarios(id) ON DELETE CASCADE,
			producto_id INTEGER REFERENCES productos(id) ON DELETE CASCADE,
			cantidad INTEGER NOT NULL DEFAULT 1,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`)
	if err != nil {
		return fmt.Errorf("error al crear tabla carritos: %v", err)
	}

	// Asegurar que existe la restricción UNIQUE
	_, err = database.DB.Exec(`
		DO $$
		BEGIN
			IF NOT EXISTS (
				SELECT 1
				FROM information_schema.table_constraints
				WHERE constraint_name = 'carritos_usuario_id_producto_key'
				AND table_name = 'carritos'
			) THEN
				ALTER TABLE carritos ADD CONSTRAINT carritos_usuario_id_producto_key UNIQUE (usuario_id, producto_id);
			END IF;
		END $$;
	`)
	if err != nil {
		return fmt.Errorf("error al asegurar restricción UNIQUE en carritos: %v", err)
	}

	// Crear índices para mejorar el rendimiento
	_, err = database.DB.Exec("CREATE INDEX IF NOT EXISTS idx_sesiones_usuario_id ON sesiones(usuario_id)")
	if err != nil {
		return fmt.Errorf("error al crear índice sesiones_usuario_id: %v", err)
	}

	_, err = database.DB.Exec("CREATE INDEX IF NOT EXISTS idx_sesiones_expires_at ON sesiones(expires_at)")
	if err != nil {
		return fmt.Errorf("error al crear índice sesiones_expires_at: %v", err)
	}

	_, err = database.DB.Exec("CREATE INDEX IF NOT EXISTS idx_carritos_usuario_id ON carritos(usuario_id)")
	if err != nil {
		return fmt.Errorf("error al crear índice carritos_usuario_id: %v", err)
	}

	_, err = database.DB.Exec("CREATE INDEX IF NOT EXISTS idx_carritos_producto_id ON carritos(producto_id)")
	if err != nil {
		return fmt.Errorf("error al crear índice carritos_producto_id: %v", err)
	}

	return nil
}

// initializeExampleProducts creates example products if they don't exist
func initializeExampleProducts() {
	// Check if products already exist
	products, err := database.GetProducts()
	if err != nil || len(products) > 0 {
		// Products already exist, don't initialize
		return
	}

	// Create example products
	exampleProducts := []struct {
		StringID    string
		Nombre      string
		Descripcion string
		Precio      float64
		Imagen      string
		Stock       int
		Categoria   string
	}{
		{
			StringID:    "smartphone",
			Nombre:      "Smartphone XYZ",
			Descripcion: "Teléfono inteligente con cámara de 48MP",
			Precio:      299.99,
			Imagen:      "https://via.placeholder.com/300x200/3498db/ffffff?text=Smartphone",
			Stock:       50,
			Categoria:   "electronicos",
		},
		{
			StringID:    "camiseta",
			Nombre:      "Camiseta Premium",
			Descripcion: "Camiseta de alta calidad con diseño moderno",
			Precio:      29.99,
			Imagen:      "https://via.placeholder.com/300x200/e74c3c/ffffff?text=Camiseta",
			Stock:       100,
			Categoria:   "ropa",
		},
		{
			StringID:    "laptop",
			Nombre:      "Laptop ABC",
			Descripcion: "Laptop potente para trabajo y entretenimiento",
			Precio:      899.99,
			Imagen:      "https://via.placeholder.com/300x200/9b59b6/ffffff?text=Laptop",
			Stock:       25,
			Categoria:   "computadoras",
		},
	}

	for _, product := range exampleProducts {
		// Insert each product into the database
		query := `INSERT INTO productos (string_id, nombre, descripcion, precio, imagen, stock, categoria) VALUES ($1, $2, $3, $4, $5, $6, $7)`
		_, err := database.DB.Exec(query, product.StringID, product.Nombre, product.Descripcion, product.Precio, product.Imagen, product.Stock, product.Categoria)
		if err != nil {
			fmt.Printf("Error al insertar producto '%s': %v\n", product.Nombre, err)
		}
	}
}

// downloadZipHandler generates and serves a ZIP file with separate HTML, CSS, and JS files
func downloadZipHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Get the current compiled store
	tiendaData, exists := store.GetTienda()
	if !exists {
		http.Error(w, "No hay tienda compilada. Por favor compile primero.", http.StatusBadRequest)
		return
	}

	// Extract CSS and JS from the generator
	cssContent := generator.CSSStyles
	jsContent := generator.JSScripts

	// Crear buffer y escritor ZIP
	buf := new(bytes.Buffer)
	zipWriter := zip.NewWriter(buf)

	// Archivo principal HTML dentro de carpeta public/
	htmlFile, err := zipWriter.Create("public/index.html")
	if err != nil {
		http.Error(w, "Error al crear archivo HTML en ZIP", http.StatusInternalServerError)
		return
	}

	// HTML que enlaza a CSS y JS externos y respeta la estructura actual de la tienda
	linkedHTML := generateLinkedHTML(tiendaData)
	if _, err = htmlFile.Write([]byte(linkedHTML)); err != nil {
		http.Error(w, "Error al escribir HTML", http.StatusInternalServerError)
		return
	}

	// CSS en public/styles.css
	cssFile, err := zipWriter.Create("public/styles.css")
	if err != nil {
		http.Error(w, "Error al crear archivo CSS en ZIP", http.StatusInternalServerError)
		return
	}
	if _, err = cssFile.Write([]byte(cssContent)); err != nil {
		http.Error(w, "Error al escribir CSS", http.StatusInternalServerError)
		return
	}

	// JS en public/script.js
	jsFile, err := zipWriter.Create("public/script.js")
	if err != nil {
		http.Error(w, "Error al crear archivo JS en ZIP", http.StatusInternalServerError)
		return
	}
	if _, err = jsFile.Write([]byte(jsContent)); err != nil {
		http.Error(w, "Error al escribir JS", http.StatusInternalServerError)
		return
	}

	// README simple en la raíz del ZIP
	readmeFile, err := zipWriter.Create("README.txt")
	if err != nil {
		http.Error(w, "Error al crear README en ZIP", http.StatusInternalServerError)
		return
	}
	readmeContent := fmt.Sprintf("Proyecto exportado desde StoreScript\n\nNombre de la tienda: %s\n\nContenido:\n- public/index.html  -> Página principal de la tienda\n- public/styles.css  -> Estilos de la tienda\n- public/script.js   -> Lógica de filtros, carrito y autenticación\n\nPara probarlo:\n1) Extrae el ZIP.\n2) Abre public/index.html en tu navegador (o sirve la carpeta public con cualquier servidor estático).\n\nLas imágenes se cargan desde las URLs definidas en tu DSL (incluyendo /static/imgs si las usas).\n", tiendaData.Config.Nombre)
	if _, err = readmeFile.Write([]byte(readmeContent)); err != nil {
		http.Error(w, "Error al escribir README", http.StatusInternalServerError)
		return
	}

	// Cerrar el ZIP
	if err = zipWriter.Close(); err != nil {
		http.Error(w, "Error al cerrar ZIP", http.StatusInternalServerError)
		return
	}

	// Cabeceras de descarga
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s.zip", tiendaData.Config.Nombre))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", buf.Len()))

	// Enviar el ZIP
	_, _ = w.Write(buf.Bytes())
}

// generateLinkedHTML creates an HTML file that links to external CSS and JS files
func generateLinkedHTML(tiendaData types.Tienda) string {
	// Create an HTML that links to external files and replica la estructura de la tienda
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="%s">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>%s</title>
    <link rel="stylesheet" href="styles.css">
    <style>
        body {
            background-color: %s;
            color: %s;
        }

        .hero h2,
        .footer h3,
        .header h1 {
            color: %s;
        }

        .btn-agregar-carrito,
        .btn-primary,
        .cart-count,
        .category-btn.active {
            background-color: %s;
            color: #ffffff;
        }

        .btn-agregar-carrito:hover,
        .btn-primary:hover,
        .category-btn.active:hover {
            background-color: %s;
        }

        .producto-precio {
            color: %s;
        }
    </style>
</head>
<body>
    <header class="header">
        <h1>%s</h1>
        <div class="header-right">
            <a href="/cart" class="cart-icon-link">
                <button class="cart-icon">
                    <span>🛒</span>
                    <span class="cart-count">0</span>
                </button>
            </a>
            <div class="auth-container">
                <button class="auth-btn" id="authBtn">Iniciar sesión/Registrarse</button>
                <div class="dropdown-menu" id="dropdownMenu">
                    <a href="/store#login" class="dropdown-item" id="loginBtn">Iniciar sesión</a>
                    <a href="/store#register" class="dropdown-item" id="registerBtn">Registrarse</a>
                </div>
            </div>
        </div>
    </header>

    <section class="hero">
        <h2>%s</h2>
        <p>Diseña con propósito. Vive con intención.</p>
    </section>

    <section class="category-filter">
        <div class="category-list">
            <button class="category-btn all active" data-category="all">Todos</button>
            %s
        </div>
    </section>

    <section class="search-bar">
        <div class="search-inner">
            <input type="text" id="productSearch" placeholder="Buscar productos..." aria-label="Buscar productos" />
        </div>
    </section>

    <div class="productos-container">
        <div class="productos-grid">
            %s
        </div>
    </div>

    <footer class="footer">
        <div class="footer-content">
            <h3>%s</h3>
            <p>Diseña con propósito. Vive con intención.</p>
            <div class="copyright">
                © 2025 %s. Todos los derechos reservados.
            </div>
        </div>
    </footer>

    <!-- Login Modal -->
    <div class="modal" id="loginModal">
        <div class="modal-content">
            <button class="close-btn" id="closeLoginModal">&times;</button>
            <h2>Iniciar sesión</h2>
            <form id="loginForm">
                <div class="form-group">
                    <label for="loginEmail">Email:</label>
                    <input type="email" id="loginEmail" name="email" required>
                </div>
                <div class="form-group">
                    <label for="loginPassword">Contraseña:</label>
                    <input type="password" id="loginPassword" name="password" required>
                </div>
                <div class="form-actions">
                    <button type="button" class="btn-secondary" id="cancelLoginBtn">Cancelar</button>
                    <button type="submit" class="btn-primary">Iniciar sesión</button>
                </div>
            </form>
        </div>
    </div>

    <!-- Register Modal -->
    <div class="modal" id="registerModal">
        <div class="modal-content">
            <button class="close-btn" id="closeRegisterModal">&times;</button>
            <h2>Registrarse</h2>
            <form id="registerForm">
                <div class="form-group">
                    <label for="registerName">Nombre:</label>
                    <input type="text" id="registerName" name="name" required>
                </div>
                <div class="form-group">
                    <label for="registerEmail">Email:</label>
                    <input type="email" id="registerEmail" name="email" required>
                </div>
                <div class="form-group">
                    <label for="registerPassword">Contraseña:</label>
                    <input type="password" id="registerPassword" name="password" required>
                </div>
                <div class="form-actions">
                    <button type="button" class="btn-secondary" id="cancelRegisterBtn">Cancelar</button>
                    <button type="submit" class="btn-primary">Registrarse</button>
                </div>
            </form>
        </div>
    </div>

    <script src="script.js"></script>
</body>
</html>`,
		tiendaData.Config.Idioma,
		tiendaData.Config.Nombre,
		tiendaData.Tema.Colores.Fondo,
		tiendaData.Tema.Colores.Texto,
		tiendaData.Tema.Colores.Titulos,
		tiendaData.Tema.Colores.Primario,
		tiendaData.Tema.Colores.Secundario,
		tiendaData.Tema.Colores.Secundario,
		tiendaData.Config.Nombre,
		generateCategoryButtons(tiendaData),
		generateProductCards(tiendaData),
		tiendaData.Config.Nombre,
		tiendaData.Config.Nombre,
	)
}

// generateCategoryButtons generates HTML for category filter buttons
func generateCategoryButtons(tiendaData types.Tienda) string {
	html := ""
	for id, categoria := range tiendaData.Categorias {
		html += fmt.Sprintf(`<button class="category-btn" data-category="%s">%s</button>
            `, id, categoria.Nombre)
	}
	return html
}

// formatSeoTags une los seo_tags en una sola cadena para que el buscador pueda usarlos
func formatSeoTags(tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	return strings.Join(tags, " ")
}

// generateProductCards generates HTML for product cards
func generateProductCards(tiendaData types.Tienda) string {
	html := ""
	for _, producto := range tiendaData.Productos {
		html += fmt.Sprintf(`
            <div class="producto" data-category="%s">
                <div class="producto-image-container">
                    <img src="%s" alt="%s" class="producto-imagen" loading="lazy">
                </div>
                <h3 class="producto-nombre">%s</h3>
                <p class="producto-descripcion">%s</p>
                <span class="producto-tags" style="display:none;">%s</span>
                <div class="producto-info">
                    <span class="producto-precio">%.2f %s</span>
                    <button class="btn-agregar-carrito" data-product-id="%s" data-product-name="%s" data-product-price="%.2f">Agregar</button>
                </div>
            </div>`,
			producto.Categoria,
			producto.Imagen,
			producto.Nombre,
			producto.Nombre,
			producto.Descripcion,
			formatSeoTags(producto.SeoTags),
			producto.Precio,
			tiendaData.Config.Moneda,
			producto.ID,
			producto.Nombre,
			producto.Precio,
		)
	}
	return html
}

// AIRequest representa la solicitud al asistente de IA
type AIRequest struct {
	Message string `json:"message"`
	Code    string `json:"code"`
}

// AIResponse representa la respuesta del asistente de IA
type AIResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Error   string `json:"error,omitempty"`
}

// aiHandler maneja las solicitudes al asistente de IA
func aiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req AIRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, "Datos inválidos", http.StatusBadRequest)
		return
	}

	// Validar que el mensaje no esté vacío
	if req.Message == "" {
		respondWithError(w, "Mensaje es requerido", http.StatusBadRequest)
		return
	}

	// Usar el backend de IA para generar la respuesta
	response, err := generateAIResponse(req.Message, req.Code)
	if err != nil {
		respondWithError(w, fmt.Sprintf("Error al generar respuesta: %v", err), http.StatusInternalServerError)
		return
	}

	// Responder con éxito
	respondWithSuccess(w, map[string]string{
		"response": response,
	}, "Respuesta generada exitosamente")
}

// generateAIResponse llama al script de Python para generar la respuesta de IA
func generateAIResponse(message, code string) (string, error) {
	// Crear el script Python programáticamente para evitar problemas de caracteres
	script := "import google.generativeai as genai\n"
	script += "import sys\n"
	script += "import json\n"
	script += "import re\n\n"
	script += "# Configura tu API key (RECOMENDADO: usa variable de entorno en produccion)\n"
	script += "API_KEY = \"AIzaSyD9GGsr8UgltC81I8xCRlPxgQv6YE9Aqas\"  # Usa tu API key real\n"
	script += "genai.configure(api_key=API_KEY)\n\n"
	script += "# Selecciona un modelo disponible (gemini-2.5-flash es rapido y eficiente)\n"
	script += "model = genai.GenerativeModel('gemini-2.5-flash')\n\n"
	script += "# Recibe el mensaje del usuario y el codigo actual\n"
	script += "user_message = sys.argv[1] if len(sys.argv) > 1 else \"\"\n"
	script += "code_context = sys.argv[2] if len(sys.argv) > 2 else \"\"\n\n"
	script += "# Detecta si el mensaje es una solicitud de modificacion de codigo\n"
	script += "is_code_modification = any(keyword in user_message.lower() for keyword in [\n"
	script += "    'cambia', 'modifica', 'agrega', 'anade', 'inserta', 'edita', 'actualiza', 'reemplaza'\n"
	script += "])\n\n"
	script += "# Prepara el prompt adaptado segun el tipo de solicitud\n"
	script += "if is_code_modification:\n"
	script += "    # Prompt especifico para modificaciones de codigo\n"
	script += "    prompt = f\"Eres un asistente de programacion especializado en StoreScript, un lenguaje de dominio especifico para crear tiendas en linea.\\n\\nEl usuario quiere modificar su codigo.\\n\\nCodigo actual:\\n{code_context}\\n\\nInstruccion del usuario: {user_message}\\n\\nPor favor, devuelve SOLO el codigo modificado, sin comentarios ni explicaciones adicionales. Asegurate de que el codigo resultante sea valido y funcional en StoreScript.\"\n"
	script += "else:\n"
	script += "    # Prompt para consultas generales\n"
	script += "    prompt = f\"Eres un asistente de programacion especializado en StoreScript, un lenguaje de dominio especifico para crear tiendas en linea. El usuario esta editando un archivo StoreScript.\\n\\nCodigo actual:\\n{code_context}\\n\\nConsulta del usuario: {user_message}\\n\\nResponde de forma clara y concisa, proporcionando sugerencias de codigo o explicaciones relevantes para el contexto de StoreScript.\"\n\n"
	script += "try:\n"
	script += "    response = model.generate_content(prompt)\n"
	script += "    result = response.text\n\n"
	script += "    # Si es una solicitud de modificacion de codigo, extrae solo el codigo del resultado\n"
	script += "    if is_code_modification:\n"
	script += "        # Busca bloques de codigo en el resultado\n"
	script += "        code_pattern = r'```(?:storescript)?\\\\n(.*?)```'\n"
	script += "        matches = re.findall(code_pattern, result, re.DOTALL)\n\n"
	script += "        if matches:\n"
	script += "            # Devuelve el primer bloque de codigo encontrado\n"
	script += "            result = matches[0].strip()\n"
	script += "        else:\n"
	script += "            # Si no hay bloques de codigo, devuelve el texto completo\n"
	script += "            result = result.strip()\n\n"
	script += "    print(result)\n"
	script += "except Exception as e:\n"
	script += "    print(f\"Error: {str(e)}\")\n"

	// Escribir el script a un archivo temporal
	scriptFile := "/tmp/gemini_request.py"
	err := ioutil.WriteFile(scriptFile, []byte(script), 0644)
	if err != nil {
		return "", fmt.Errorf("error creando script temporal: %v", err)
	}

	// Preparar los argumentos para el script Python
	args := []string{scriptFile, message, code}

	// Ejecutar el script Python
	cmd := exec.Command("python3", args...)
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err = cmd.Run()
	if err != nil {
		return "", fmt.Errorf("error ejecutando script Python: %v, stderr: %s", err, stderr.String())
	}

	response := strings.TrimSpace(out.String())
	if strings.HasPrefix(response, "Error:") {
		return "", fmt.Errorf(response)
	}

	return response, nil
}
