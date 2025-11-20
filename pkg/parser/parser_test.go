package parser

import (
	"testing"
)

func TestParserInitialization(t *testing.T) {
	input := "tienda { config { nombre = \"Test\" } }"
	parser := NewParser(input)

	if parser == nil {
		t.Error("Expected parser to be initialized, got nil")
	}

	if parser.Lexer == nil {
		t.Error("Expected lexer to be initialized, got nil")
	}

	if len(parser.TiendaData.Categorias) != 0 {
		t.Errorf("Expected Categorias map to be empty, got %d elements", len(parser.TiendaData.Categorias))
	}
	if len(parser.TiendaData.Productos) != 0 {
		t.Errorf("Expected Productos map to be empty, got %d elements", len(parser.TiendaData.Productos))
	}
}

func TestParserWithSimpleStore(t *testing.T) {
	input := `tienda {
    config {
        nombre = "Test Store"
        moneda = USD
        idioma = es
    }
}`
	parser := NewParser(input)

	// Execute parsing
	parser.Parse()

	tienda := parser.GetTienda()

	if tienda.Config.Nombre != "Test Store" {
		t.Errorf("Expected store name to be 'Test Store', got '%s'", tienda.Config.Nombre)
	}
	if tienda.Config.Moneda != "USD" {
		t.Errorf("Expected store currency to be 'USD', got '%s'", tienda.Config.Moneda)
	}
	if tienda.Config.Idioma != "es" {
		t.Errorf("Expected store language to be 'es', got '%s'", tienda.Config.Idioma)
	}
}

func TestParserWithProduct(t *testing.T) {
	input := `tienda {
    config {
        nombre = "Test Store"
        moneda = USD
        idioma = es
    }
    producto "test_product" {
        nombre = "Test Product"
        descripcion = "Test Description"
        precio = 19.99
        stock = 10
    }
}`
	parser := NewParser(input)

	// Execute parsing
	parser.Parse()

	tienda := parser.GetTienda()

	if len(tienda.Productos) != 1 {
		t.Errorf("Expected 1 product, got %d", len(tienda.Productos))
	}

	product, exists := tienda.Productos["test_product"]
	if !exists {
		t.Errorf("Expected product with ID 'test_product' to exist")
	} else {
		if product.Nombre != "Test Product" {
			t.Errorf("Expected product name to be 'Test Product', got '%s'", product.Nombre)
		}
		if product.Descripcion != "Test Description" {
			t.Errorf("Expected product description to be 'Test Description', got '%s'", product.Descripcion)
		}
		if product.Precio != 19.99 {
			t.Errorf("Expected product price to be 19.99, got %f", product.Precio)
		}
		if product.Stock != 10 {
			t.Errorf("Expected product stock to be 10, got %d", product.Stock)
		}
	}
}