package generator

import (
	"compiladordeep/regresar/internal/types"
	"strings"
	"testing"
)

func TestGeneratorInitialization(t *testing.T) {
	generator := NewGenerator()

	if generator == nil {
		t.Error("Expected generator to be initialized, got nil")
	}
}

func TestGenerateHTML(t *testing.T) {
	// Create test store data
	testTienda := types.Tienda{
		Config: types.Config{
			Nombre: "Test Store",
			Moneda: "USD",
			Idioma: "es",
		},
		Tema: types.Tema{
			Colores: types.Colores{
				Primario: "#3498db",
			},
			Layout: types.Layout{
				Estructura: "grid_tres",
			},
		},
		Categorias: make(map[string]types.Categoria),
		Productos:  make(map[string]types.Producto),
	}

	// Generate HTML
	html, err := GenerateHTML(testTienda)
	if err != nil {
		t.Errorf("Expected no error when generating HTML, got %v", err)
	}

	if html == "" {
		t.Error("Expected generated HTML to not be empty")
	}

	// Check if HTML contains expected elements
	if !strings.Contains(html, "Test Store") {
		t.Error("Expected generated HTML to contain store name 'Test Store'")
	}

	if !strings.Contains(html, "es") {
		t.Error("Expected generated HTML to contain language 'es'")
	}

	// Check if HTML contains CSS and JS references (they should be embedded)
	if !strings.Contains(html, "font-family") {
		t.Error("Expected generated HTML to contain CSS content")
	}

	if !strings.Contains(html, "DOMContentLoaded") {
		t.Error("Expected generated HTML to contain JavaScript content")
	}
}

func TestGenerateHTMLWithProduct(t *testing.T) {
	// Create test store data with a product
	testTienda := types.Tienda{
		Config: types.Config{
			Nombre: "Test Store with Product",
			Moneda: "USD",
			Idioma: "en",
		},
		Categorias: make(map[string]types.Categoria),
		Productos: map[string]types.Producto{
			"test_product": {
				ID:          "test_product",
				Nombre:      "Test Product",
				Descripcion: "Test Description",
				Precio:      29.99,
				Stock:       5,
				Imagen:      "test.jpg",
			},
		},
	}

	// Generate HTML
	html, err := GenerateHTML(testTienda)
	if err != nil {
		t.Errorf("Expected no error when generating HTML, got %v", err)
	}

	if html == "" {
		t.Error("Expected generated HTML to not be empty")
	}

	// Check if HTML contains expected elements
	if !strings.Contains(html, "Test Store with Product") {
		t.Error("Expected generated HTML to contain store name 'Test Store with Product'")
	}

	if !strings.Contains(html, "Test Product") {
		t.Error("Expected generated HTML to contain product name 'Test Product'")
	}

	if !strings.Contains(html, "29.99") {
		t.Error("Expected generated HTML to contain product price '29.99'")
	}
}

func TestGenerateHTMLWithCategory(t *testing.T) {
	// Create test store data with a category
	testTienda := types.Tienda{
		Config: types.Config{
			Nombre: "Test Store with Category",
			Moneda: "EUR",
			Idioma: "es",
		},
		Categorias: map[string]types.Categoria{
			"electronics": {
				ID:          "electronics",
				Nombre:      "Electronics",
				Descripcion: "Electronic items",
			},
		},
		Productos: make(map[string]types.Producto),
	}

	// Generate HTML
	html, err := GenerateHTML(testTienda)
	if err != nil {
		t.Errorf("Expected no error when generating HTML, got %v", err)
	}

	if html == "" {
		t.Error("Expected generated HTML to not be empty")
	}

	// Check if HTML contains expected elements
	if !strings.Contains(html, "Test Store with Category") {
		t.Error("Expected generated HTML to contain store name 'Test Store with Category'")
	}

	if !strings.Contains(html, "Electronics") {
		t.Error("Expected generated HTML to contain category name 'Electronics'")
	}
}