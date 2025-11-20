package store

import (
	"compiladordeep/regresar/internal/types"
	"testing"
)

func TestStoreManagerInitialization(t *testing.T) {
	manager := GetDefaultStoreManager()

	if manager == nil {
		t.Error("Expected store manager to be initialized, got nil")
	}

	tienda, valida := manager.GetTienda()
	if valida {
		t.Error("Expected store to be invalid initially")
	}
	if len(tienda.Categorias) != 0 {
		t.Errorf("Expected initial categories map to be empty, got %d elements", len(tienda.Categorias))
	}
	if len(tienda.Productos) != 0 {
		t.Errorf("Expected initial products map to be empty, got %d elements", len(tienda.Productos))
	}
}

func TestStoreManagerSetAndGet(t *testing.T) {
	manager := GetDefaultStoreManager()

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
		},
		Categorias: make(map[string]types.Categoria),
		Productos:  make(map[string]types.Producto),
	}

	// Set the store data
	manager.SetTienda(testTienda)

	// Get the store data
	retrievedTienda, isValid := manager.GetTienda()

	if !isValid {
		t.Error("Expected store to be valid after setting")
	}

	if retrievedTienda.Config.Nombre != "Test Store" {
		t.Errorf("Expected store name to be 'Test Store', got '%s'", retrievedTienda.Config.Nombre)
	}

	if retrievedTienda.Config.Moneda != "USD" {
		t.Errorf("Expected store currency to be 'USD', got '%s'", retrievedTienda.Config.Moneda)
	}
}

func TestGlobalStoreFunctions(t *testing.T) {
	// Create test store data
	testTienda := types.Tienda{
		Config: types.Config{
			Nombre: "Global Test Store",
			Moneda: "EUR",
			Idioma: "en",
		},
		Categorias: make(map[string]types.Categoria),
		Productos:  make(map[string]types.Producto),
	}

	// Use global function to set store
	SetTienda(testTienda)

	// Use global function to get store
	retrievedTienda, isValid := GetTienda()

	if !isValid {
		t.Error("Expected store to be valid after setting with global function")
	}

	if retrievedTienda.Config.Nombre != "Global Test Store" {
		t.Errorf("Expected store name to be 'Global Test Store', got '%s'", retrievedTienda.Config.Nombre)
	}

	if retrievedTienda.Config.Moneda != "EUR" {
		t.Errorf("Expected store currency to be 'EUR', got '%s'", retrievedTienda.Config.Moneda)
	}
}