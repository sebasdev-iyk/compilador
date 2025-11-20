package types

import (
	"testing"
)

func TestConfig(t *testing.T) {
	config := Config{
		Nombre: "Test Store",
		Moneda: "USD",
		Idioma: "es",
	}

	if config.Nombre != "Test Store" {
		t.Errorf("Expected Nombre to be 'Test Store', got '%s'", config.Nombre)
	}
	if config.Moneda != "USD" {
		t.Errorf("Expected Moneda to be 'USD', got '%s'", config.Moneda)
	}
	if config.Idioma != "es" {
		t.Errorf("Expected Idioma to be 'es', got '%s'", config.Idioma)
	}
}

func TestTienda(t *testing.T) {
	tienda := Tienda{
		Config: Config{
			Nombre: "Test Store",
			Moneda: "USD",
			Idioma: "es",
		},
		Categorias: make(map[string]Categoria),
		Productos:  make(map[string]Producto),
	}

	if tienda.Config.Nombre != "Test Store" {
		t.Errorf("Expected Config.Nombre to be 'Test Store', got '%s'", tienda.Config.Nombre)
	}
	if len(tienda.Categorias) != 0 {
		t.Errorf("Expected Categorias map to be empty, got %d elements", len(tienda.Categorias))
	}
	if len(tienda.Productos) != 0 {
		t.Errorf("Expected Productos map to be empty, got %d elements", len(tienda.Productos))
	}
}