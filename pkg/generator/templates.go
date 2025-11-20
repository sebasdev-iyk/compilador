package generator

import (
	"compiladordeep/regresar/internal/types"
	"html/template"
)

// HTMLTemplate is the main template for the store
const HTMLTemplate = `
<!DOCTYPE html>
<html lang="{{.Config.Idioma}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Config.Nombre}}</title>
    <style>{{.CSS}}</style>
    <!-- Overrides de tema generados desde el DSL -->
    <style>
        body {
            background-color: {{.Tema.Colores.Fondo}};
            color: {{.Tema.Colores.Texto}};
        }

        .hero h2,
        .footer h3,
        .header h1 {
            color: {{.Tema.Colores.Titulos}};
        }

        .btn-agregar-carrito,
        .btn-primary,
        .cart-count,
        .category-btn.active {
            background-color: {{.Tema.Colores.Primario}};
            color: #ffffff;
        }

        .btn-agregar-carrito:hover,
        .btn-primary:hover,
        .category-btn.active:hover {
            background-color: {{.Tema.Colores.Secundario}};
        }

        .producto-precio {
            color: {{.Tema.Colores.Secundario}};
        }

        /* Layout: columnas de la grilla según estructura */
        {{if eq .Tema.Layout.Estructura "grid_uno"}}
        .productos-grid {
            grid-template-columns: repeat(1, minmax(0, 1fr));
        }
        {{else if eq .Tema.Layout.Estructura "grid_dos"}}
        .productos-grid {
            grid-template-columns: repeat(2, minmax(0, 1fr));
        }
        {{else if eq .Tema.Layout.Estructura "grid_tres"}}
        .productos-grid {
            grid-template-columns: repeat(3, minmax(0, 1fr));
        }
        {{else if eq .Tema.Layout.Estructura "grid_cuatro"}}
        .productos-grid {
            grid-template-columns: repeat(4, minmax(0, 1fr));
        }
        {{end}}

        /* Layout: estilo de botones */
        {{if eq .Tema.Layout.Botones "cuadrado"}}
        .btn-agregar-carrito,
        .btn-primary,
        .btn-secondary,
        .category-btn {
            border-radius: 0.375rem;
        }
        {{else}}
        .btn-agregar-carrito,
        .btn-primary,
        .btn-secondary,
        .category-btn {
            border-radius: 9999px;
        }
        {{end}}

        /* Layout: alineación de tarjetas */
        {{if eq .Tema.Layout.Alineacion "centro"}}
        .productos-grid {
            justify-items: center;
        }
        {{else if eq .Tema.Layout.Alineacion "derecha"}}
        .productos-grid {
            justify-items: end;
        }
        {{else}}
        .productos-grid {
            justify-items: start;
        }
        {{end}}
    </style>
</head>
<body>
    <header class="header">
        <h1>{{.Config.Nombre}}</h1>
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
        <h2>{{.Config.Nombre}}</h2>
        <p>Diseña con propósito. Vive con intención.</p>
    </section>

    <section class="category-filter">
        <div class="category-list">
            <button class="category-btn all active" data-category="all">Todos</button>
            {{range $id, $categoria := .Categorias}}
            <button class="category-btn" data-category="{{$id}}">{{$categoria.Nombre}}</button>
            {{end}}
        </div>
    </section>

    <section class="search-bar">
        <div class="search-inner">
            <input type="text" id="productSearch" placeholder="Buscar productos..." aria-label="Buscar productos" />
        </div>
    </section>

    <div class="productos-container">
        <div class="productos-grid">
            {{range .Productos}}
            <div class="producto" data-category="{{.Categoria}}">
                <div class="producto-image-container">
                    {{if .Imagen}}<img src="{{.Imagen}}" alt="{{.Nombre}}" class="producto-imagen" loading="lazy">{{end}}
                </div>
                <h3 class="producto-nombre">{{.Nombre}}</h3>
                <p class="producto-descripcion">{{.Descripcion}}</p>
                <!-- Tags SEO como texto oculto para búsquedas -->
                <span class="producto-tags" style="display:none;">{{range .SeoTags}}{{.}} {{end}}</span>
                <div class="producto-info">
                    <span class="producto-precio">{{printf "%.2f" .Precio}} {{$.Config.Moneda}}</span>
                    <button class="btn-agregar-carrito" data-product-id="{{.ID}}" data-product-name="{{.Nombre}}" data-product-price="{{.Precio}}">Agregar</button>
                </div>
            </div>
            {{end}}
        </div>
    </div>

    <footer class="footer">
        <div class="footer-content">
            <h3>{{.Config.Nombre}}</h3>
            <p>Diseña con propósito. Vive con intención.</p>
            <div class="copyright">
                © 2025 {{.Config.Nombre}}. Todos los derechos reservados.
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

    <script>{{.JS}}</script>
</body>
</html>
`

// HTMLTemplateData represents the data structure for the HTML template
type HTMLTemplateData struct {
	types.Tienda
	CSS template.CSS
	JS  template.JS
}

// CartTemplate is the template for the shopping cart page
const CartTemplate = `
<!DOCTYPE html>
<html lang="{{.Config.Idioma}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Carrito - {{.Config.Nombre}}</title>
    <style>{{.CSS}}</style>
</head>
<body>
    <header class="header">
        <h1>{{.Config.Nombre}}</h1>
        <div class="header-right">
            <a href="/store" class="cart-icon-link">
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

    <section class="cart-section">
        <div class="cart-container">
            <h2>Tu Carrito de Compras</h2>

            <div class="cart-items" id="cartItems">
                <!-- Cart items will be populated dynamically by JavaScript -->
                <div class="loading-cart">Cargando carrito...</div>
            </div>

            <div class="cart-summary">
                <div class="summary-row">
                    <span>Subtotal:</span>
                    <span class="summary-amount" id="cartSubtotal">$0.00 {{.Config.Moneda}}</span>
                </div>
                <div class="summary-row">
                    <span>Envío:</span>
                    <span class="summary-amount">$0.00 {{.Config.Moneda}}</span>
                </div>
                <div class="summary-row total-row">
                    <strong>Total:</strong>
                    <strong class="summary-amount" id="cartTotal">$0.00 {{.Config.Moneda}}</strong>
                </div>

                <div class="cart-actions">
                    <a href="/store" class="btn-secondary">Continuar Comprando</a>
                    <button class="btn-primary" id="checkoutBtn">Proceder al Pago</button>
                </div>
            </div>
        </div>
    </section>

    <footer class="footer">
        <div class="footer-content">
            <h3>{{.Config.Nombre}}</h3>
            <p>Diseña con propósito. Vive con intención.</p>
            <div class="copyright">
                © 2025 {{.Config.Nombre}}. Todos los derechos reservados.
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

    <script>{{.JS}}</script>
    <script>
        // Wait for all scripts to be loaded and functions to be available
        function waitForFunctionsAndExecute() {
            // Check if all required functions are available in the global scope
            if (typeof loadCurrentUser === 'function' &&
                typeof loadCart === 'function' &&
                typeof updateCartItem === 'function' &&
                typeof removeFromCart === 'function' &&
                typeof updateCartCount === 'function') {

                console.log('All required functions are available, initializing cart page...');

                // Initialize cart page functionality
                initializeCartPage();
            } else {
                console.log('Functions still not ready, waiting... Available:', {
                    loadCurrentUser: typeof loadCurrentUser,
                    loadCart: typeof loadCart,
                    updateCartItem: typeof updateCartItem,
                    removeFromCart: typeof removeFromCart,
                    updateCartCount: typeof updateCartCount
                });

                // Use a slightly longer delay and a counter to avoid infinite loops
                setTimeout(waitForFunctionsAndExecute, 200);
            }
        }

        // Function to initialize cart page after functions are ready
        function initializeCartPage() {
            console.log('Cart page initialization started, all functions are available...');

            // Load current user first, then load cart
            loadCurrentUser()
                .then(() => {
                    console.log('User loaded, now loading cart items');
                    console.log('currentUser after loading:', currentUser);
                    // Load and display cart items after user is loaded
                    loadAndDisplayCart();
                })
                .catch(error => {
                    console.error('Error loading current user:', error);
                    // Even if user loading fails, try to call loadAndDisplayCart to handle appropriately
                    loadAndDisplayCart();
                });

            // Add checkout button functionality
            const checkoutBtn = document.getElementById('checkoutBtn');
            if (checkoutBtn) {
                console.log('Checkout button found, adding event listener');
                checkoutBtn.addEventListener('click', function() {
                    if (!currentUser) {
                        alert('Por favor inicie sesión para proceder al pago');
                        window.location.href = '/store#login';
                        return;
                    }

                    // Redirigir a la nueva página de checkout detallada
                    window.location.href = '/checkout';
                });
            } else {
                console.warn('Checkout button not found');
            }
        }

        // Function to load and display cart items
        function loadAndDisplayCart() {
            console.log('loadAndDisplayCart called, currentUser:', currentUser);
            console.log('currentUser object:', currentUser);

            if (currentUser) {
                console.log('User is authenticated, loading cart for user ID:', currentUser.id);
                loadCart()
                    .then(data => {
                        console.log('Cart data loaded from API:', data);
                        console.log('Data structure check - data exists:', !!data, 'data.items exists:', !!data.items, 'data.items type:', typeof data.items, 'data.items isArray:', Array.isArray(data.items));
                        if (data && data.items) {
                            console.log('Items in cart:', data.items);
                            console.log('Number of items:', data.items.length);
                            displayCartItems(data.items);
                            updateCartSummary(data.total || 0);
                        } else {
                            console.log('No cart data or items available, data received:', data);
                            const container = document.getElementById('cartItems');
                            if (container) {
                                container.innerHTML = '<p>El carrito está vacío o error al cargar los datos (data: ' + JSON.stringify(data) + ')</p>';
                            }
                        }
                    })
                    .catch(error => {
                        console.error('Error loading cart from API:', error);
                        console.error('Full error object:', error);
                        const container = document.getElementById('cartItems');
                        if (container) {
                            container.innerHTML = '<p>Error al cargar el carrito: ' + (error.message || JSON.stringify(error)) + '</p>';
                        }
                    });
            } else {
                console.log('No current user, showing login message');
                const container = document.getElementById('cartItems');
                if (container) {
                    container.innerHTML = '<p>No hay usuario autenticado. Por favor inicie sesión para ver su carrito.</p>';
                }
            }
        }

        // Function to display cart items
        function displayCartItems(items) {
            console.log('displayCartItems called with items:', items);
            console.log('Items type check - items exist:', !!items, 'isArray:', Array.isArray(items));

            const container = document.getElementById('cartItems');
            if (container) {
                if (items && Array.isArray(items) && items.length > 0) {
                    console.log('Displaying', items.length, 'items in cart');
                    let html = '';
                    items.forEach((item, index) => {
                        console.log('Processing item ' + index + ':', item);
                        console.log('Item details - id:', item.producto_id, 'nombre:', item.nombre, 'descripcion:', item.descripcion, 'precio:', item.precio, 'cantidad:', item.cantidad, 'imagen:', item.imagen);

                        html += '<div class="cart-item" data-product-id="' + (item.producto_id || item.id) + '">';
                        html += '    <div class="cart-item-image">';
                        html += '        <img src="' + (item.imagen || 'https://via.placeholder.com/150') + '" alt="' + (item.nombre || 'Producto') + '" class="producto-imagen">';
                        html += '    </div>';
                        html += '    <div class="cart-item-details">';
                        html += '        <h3>' + (item.nombre || 'Producto sin nombre') + '</h3>';
                        html += '        <p class="producto-descripcion">' + (item.descripcion || 'Sin descripción') + '</p>';
                        html += '        <div class="producto-info">';
                        html += '            <span class="producto-precio">' + (item.precio ? item.precio.toFixed(2) : '0.00') + ' {{.Config.Moneda}}</span>';
                        html += '        </div>';
                        html += '    </div>';
                        html += '    <div class="cart-item-quantity">';
                        html += '        <input type="number" value="' + item.cantidad + '" min="1" class="quantity-input" data-product-id="' + (item.producto_id || item.id) + '">';
                        html += '        <button class="remove-item-btn btn-secondary" data-product-id="' + (item.producto_id || item.id) + '">Eliminar</button>';
                        html += '    </div>';
                        html += '</div>';
                    });
                    container.innerHTML = html;

                    // Add event listeners to the new quantity inputs and remove buttons
                    const quantityInputs = document.querySelectorAll('.quantity-input');
                    console.log('Found ' + quantityInputs.length + ' quantity inputs');
                    if (quantityInputs) {
                        quantityInputs.forEach(input => {
                            input.addEventListener('change', function() {
                                const productId = this.getAttribute('data-product-id') || this.closest('.cart-item').getAttribute('data-product-id');
                                const newQuantity = parseInt(this.value);

                                if (newQuantity < 1) {
                                    this.value = 1;
                                    return;
                                }

                                console.log('Quantity changed for product ID:', productId, 'to value:', newQuantity);
                                if (currentUser) {
                                    updateCartItem(productId, newQuantity)
                                        .then(() => {
                                            console.log('Item quantity updated successfully, reloading cart');
                                            loadAndDisplayCart(); // Reload to update totals
                                            updateCartCount(); // Update cart count in header
                                        })
                                        .catch(error => {
                                            console.error('Error updating cart item:', error);
                                            alert('Error al actualizar cantidad: ' + (error.message || 'Error desconocido'));
                                        });
                                }
                            });
                        });
                    }

                    const removeItemButtons = document.querySelectorAll('.remove-item-btn');
                    console.log('Found ' + removeItemButtons.length + ' remove buttons');
                    if (removeItemButtons) {
                        removeItemButtons.forEach(button => {
                            button.addEventListener('click', function() {
                                const productId = this.getAttribute('data-product-id') || this.closest('.cart-item').getAttribute('data-product-id');
                                console.log('Remove button clicked for product ID:', productId);

                                if (currentUser) {
                                    removeFromCart(productId)
                                        .then(() => {
                                            console.log('Item removed successfully, reloading cart');
                                            loadAndDisplayCart(); // Reload to update the list
                                            updateCartCount(); // Update cart count in header
                                        })
                                        .catch(error => {
                                            console.error('Error removing item:', error);
                                            alert('Error al eliminar producto: ' + (error.message || 'Error desconocido'));
                                        });
                                }
                            });
                        });
                    }
                } else {
                    console.log('No items to display, showing empty cart message');
                    if (items === null || items === undefined) {
                        container.innerHTML = '<p>No se pudieron cargar los datos del carrito</p>';
                    } else if (Array.isArray(items) && items.length === 0) {
                        container.innerHTML = '<p>El carrito está vacío</p>';
                    } else {
                        container.innerHTML = '<p>No hay artículos en el carrito</p>';
                    }
                }
            } else {
                console.error('Cart items container not found');
                console.log('Available elements with id "cartItems":', document.querySelectorAll('#cartItems').length);
            }
        }

        // Function to update cart summary
        function updateCartSummary(total) {
            console.log('updateCartSummary called with total:', total);
            const subtotalElement = document.getElementById('cartSubtotal');
            const totalElement = document.getElementById('cartTotal');

            if (subtotalElement) {
                console.log('Updating subtotal element with value:', total.toFixed(2) + ' {{.Config.Moneda}}');
                subtotalElement.textContent = total.toFixed(2) + ' {{.Config.Moneda}}';
            } else {
                console.warn('Subtotal element not found');
            }

            if (totalElement) {
                console.log('Updating total element with value:', total.toFixed(2) + ' {{.Config.Moneda}}');
                totalElement.textContent = total.toFixed(2) + ' {{.Config.Moneda}}';
            } else {
                console.warn('Total element not found');
            }
        }

        // Wait for page to be fully loaded and functions to be available - using window load event
        window.addEventListener('load', function() {
            console.log('Window loaded, waiting for functions to be available...');
            setTimeout(waitForFunctionsAndExecute, 100); // Small delay to ensure scripts have fully loaded
        });

        // Also try to initialize on DOMContentLoaded as a fallback
        if (document.readyState === 'loading') {
            document.addEventListener('DOMContentLoaded', function() {
                console.log('DOMContentLoaded, trying to wait for functions...');
                setTimeout(waitForFunctionsAndExecute, 100);
            });
        } else {
            // Document already loaded, try to wait for functions
            console.log('Document already loaded, trying to wait for functions...');
            setTimeout(waitForFunctionsAndExecute, 100);
        }
    </script>
</body>
</html>
`

// CheckoutTemplate is the template for the checkout page
const CheckoutTemplate = `
<!DOCTYPE html>
<html lang="{{.Config.Idioma}}">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Checkout - {{.Config.Nombre}}</title>
    <style>{{.CSS}}</style>
</head>
<body>
    <header class="header">
        <h1>{{.Config.Nombre}}</h1>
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

    <section class="cart-section">
        <div class="cart-container">
            <h2>Finalizar compra</h2>

            <div id="checkoutSummary" class="checkout-summary">
                <!-- Resumen del carrito se inyectará por JS usando la API de carrito -->
                <p>Cargando resumen de tu pedido...</p>
            </div>

            <div class="checkout-form">
                <h3>Datos de pago</h3>
                <form id="paymentForm">
                    <div class="form-group">
                        <label>Método de pago</label>
                        <div class="payment-methods">
                            <label><input type="radio" name="paymentMethod" value="tarjeta" checked> Tarjeta de crédito/débito</label>
                            <label><input type="radio" name="paymentMethod" value="yape"> Yape</label>
                            <label><input type="radio" name="paymentMethod" value="efectivo"> Pago contra entrega</label>
                        </div>
                    </div>

                    <div id="cardFields">
                        <div class="form-group">
                            <label for="cardName">Nombre en la tarjeta</label>
                            <input type="text" id="cardName" name="cardName" required>
                        </div>
                        <div class="form-group">
                            <label for="cardNumber">Número de tarjeta</label>
                            <input type="text" id="cardNumber" name="cardNumber" maxlength="19" placeholder="0000 0000 0000 0000" required>
                        </div>
                        <div class="form-row">
                            <div class="form-group">
                                <label for="cardExp">Vencimiento</label>
                                <input type="text" id="cardExp" name="cardExp" maxlength="5" placeholder="MM/AA" required>
                            </div>
                            <div class="form-group">
                                <label for="cardCvc">CVC</label>
                                <input type="text" id="cardCvc" name="cardCvc" maxlength="4" required>
                            </div>
                        </div>
                    </div>

                    <div id="yapeFields" style="display:none;">
                        <div class="form-group">
                            <p>Escanea el código QR de Yape o ingresa tu número asociado. Este flujo es simulado.</p>
                            <label for="yapePhone">Número Yape</label>
                            <input type="text" id="yapePhone" name="yapePhone" placeholder="9XX XXX XXX">
                        </div>
                    </div>

                    <div id="cashFields" style="display:none;">
                        <div class="form-group">
                            <p>Pagas en efectivo al momento de recibir tu pedido.</p>
                        </div>
                    </div>

                    <div class="form-group">
                        <label for="address">Dirección de envío</label>
                        <textarea id="address" name="address" rows="3" required></textarea>
                    </div>

                    <div class="cart-summary">
                        <div class="summary-row total-row">
                            <strong>Total a pagar:</strong>
                            <strong class="summary-amount" id="checkoutTotal">$0.00 {{.Config.Moneda}}</strong>
                        </div>
                    </div>

                    <div class="cart-actions">
                        <a href="/cart" class="btn-secondary">Volver al carrito</a>
                        <button type="submit" class="btn-primary" id="confirmPaymentBtn">Confirmar Pago</button>
                    </div>
                </form>

                <div id="checkoutMessage" class="checkout-message"></div>
            </div>
        </div>
    </section>

    <footer class="footer">
        <div class="footer-content">
            <h3>{{.Config.Nombre}}</h3>
            <p>Diseña con propósito. Vive con intención.</p>
            <div class="copyright">
                © 2025 {{.Config.Nombre}}. Todos los derechos reservados.
            </div>
        </div>
    </footer>

    <script>{{.JS}}</script>
    <script>
        // Inicializar checkout usando las mismas funciones globales
        function initCheckoutPage() {
            if (typeof loadCurrentUser !== 'function' || typeof loadCart !== 'function') {
                console.log('Funciones de carrito/usuario aún no disponibles en checkout');
                setTimeout(initCheckoutPage, 200);
                return;
            }

            loadCurrentUser()
                .then(() => {
                    if (!currentUser) {
                        alert('Por favor inicie sesión para continuar con el pago');
                        window.location.href = '/store#login';
                        return;
                    }

                    return loadCart();
                })
                .then(data => {
                    if (!data) return;
                    const container = document.getElementById('checkoutSummary');
                    const totalEl = document.getElementById('checkoutTotal');

                    if (data.items && data.items.length > 0) {
                        let html = '<ul class="checkout-items">';
                        data.items.forEach(item => {
                            html += '<li>' +
                                '<span class="item-name">' + (item.nombre || 'Producto') + '</span>' +
                                '<span class="item-qty">x' + (item.cantidad || 1) + '</span>' +
                                '<span class="item-price">' + (item.precio ? item.precio.toFixed(2) : '0.00') + ' {{.Config.Moneda}}</span>' +
                                '</li>';
                        });
                        html += '</ul>';
                        container.innerHTML = html;

                        if (typeof data.total === 'number' && totalEl) {
                            totalEl.textContent = data.total.toFixed(2) + ' {{.Config.Moneda}}';
                        }
                    } else {
                        container.innerHTML = '<p>Tu carrito está vacío.</p>';
                        if (totalEl) {
                            totalEl.textContent = '0.00 {{.Config.Moneda}}';
                        }
                    }
                })
                .catch(err => {
                    console.error('Error cargando resumen de checkout:', err);
                    const container = document.getElementById('checkoutSummary');
                    if (container) {
                        container.innerHTML = '<p>Error al cargar el resumen del pedido.</p>';
                    }
                });

            const form = document.getElementById('paymentForm');
            if (form) {
                const methodInputs = form.querySelectorAll('input[name="paymentMethod"]');
                const cardFields = document.getElementById('cardFields');
                const yapeFields = document.getElementById('yapeFields');
                const cashFields = document.getElementById('cashFields');

                function updateMethodVisibility() {
                    let method = 'tarjeta';
                    methodInputs.forEach(input => {
                        if (input.checked) method = input.value;
                    });

                    if (cardFields) cardFields.style.display = method === 'tarjeta' ? 'block' : 'none';
                    if (yapeFields) yapeFields.style.display = method === 'yape' ? 'block' : 'none';
                    if (cashFields) cashFields.style.display = method === 'efectivo' ? 'block' : 'none';
                }

                methodInputs.forEach(input => {
                    input.addEventListener('change', updateMethodVisibility);
                });
                updateMethodVisibility();

                form.addEventListener('submit', function(e) {
                    e.preventDefault();

                    let method = 'tarjeta';
                    methodInputs.forEach(input => {
                        if (input.checked) method = input.value;
                    });

                    if (!confirm('Confirmar pago con método: ' + method.toUpperCase() + '?')) {
                        return;
                    }

                    const messageEl = document.getElementById('checkoutMessage');
                    if (messageEl) {
                        messageEl.textContent = '';
                    }

                    fetch('/api/checkout', {
                        method: 'POST',
                        headers: {
                            'Content-Type': 'application/json'
                        },
                        body: JSON.stringify({
                            metodo_pago: method
                        })
                    })
                        .then(response => response.json())
                        .then(data => {
                            if (!data.success) {
                                alert(data.message || 'Error al procesar el pago');
                                return;
                            }

                            if (messageEl) {
                                messageEl.innerHTML = '<p class="success">Pago realizado con éxito. ¡Gracias por tu compra!</p>';
                            }

                            form.querySelectorAll('input, textarea, button').forEach(el => {
                                el.disabled = true;
                            });

                            if (typeof updateCartCount === 'function') {
                                updateCartCount();
                            }
                        })
                        .catch(err => {
                            console.error('Error en checkout:', err);
                            alert('Error de conexión al procesar el pago');
                        });
                });
            }
        }

        window.addEventListener('load', initCheckoutPage);
    </script>
</body>
</html>
`

// GetTemplate returns the parsed HTML template for the store
func GetTemplate() (*template.Template, error) {
	return template.New("tienda").Parse(HTMLTemplate)
}

// GetCartTemplate returns the parsed HTML template for the shopping cart
func GetCartTemplate() (*template.Template, error) {
	return template.New("carrito").Parse(CartTemplate)
}

// GetCheckoutTemplate returns the parsed HTML template for the checkout page
func GetCheckoutTemplate() (*template.Template, error) {
	return template.New("checkout").Parse(CheckoutTemplate)
}
