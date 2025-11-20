package store

import (
	"compiladordeep/regresar/internal/types"
	"sync"
)

// StoreManager manages the store data in a thread-safe manner
type StoreManager struct {
	tienda types.Tienda
	valida bool
	mutex  sync.RWMutex
}

var defaultManager = &StoreManager{
	tienda: types.Tienda{
		Categorias: make(map[string]types.Categoria),
		Productos:  make(map[string]types.Producto),
	},
	valida: false,
}

// SetTienda sets the store data
func (sm *StoreManager) SetTienda(tienda types.Tienda) {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()
	sm.tienda = tienda
	sm.valida = true
}

// GetTienda returns the store data and whether it's valid
func (sm *StoreManager) GetTienda() (types.Tienda, bool) {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()
	return sm.tienda, sm.valida
}

// GetDefaultStoreManager returns the default store manager instance
func GetDefaultStoreManager() *StoreManager {
	return defaultManager
}

// SetTienda sets the store data in the default manager
func SetTienda(tienda types.Tienda) {
	defaultManager.SetTienda(tienda)
}

// GetTienda returns the store data and whether it's valid from the default manager
func GetTienda() (types.Tienda, bool) {
	return defaultManager.GetTienda()
}