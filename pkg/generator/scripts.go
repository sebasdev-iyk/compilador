package generator

// JSScripts contains the JavaScript functionality for the store
const JSScripts = `
        // Shopping cart and authentication functionality
        // cartItems - variable to hold references to cart item elements for functionality
        // Define functions in global scope first so they're available to other scripts
        let currentUser = null;
        let cartCount = null;

        // API functions
        function login(email, password) {
            console.log('Intentando iniciar sesión:', { email: email });
            return fetch('/api/login', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify({ email, password })
            })
            .then(response => {
                console.log('Respuesta de /api/login:', response.status, response.statusText);
                if (!response.ok) {
                    return response.json()
                        .then(err => {
                            console.error('Error del servidor en login:', err);
                            return Promise.reject(err);
                        })
                        .catch(jsonErr => {
                            console.error('Error al parsear respuesta de error en login:', jsonErr);
                            return Promise.reject(new Error('HTTP Error: ' + response.status + ' ' + response.statusText));
                        });
                }
                return response.json();
            })
            .then(data => {
                console.log('Datos recibidos en login:', data);
                if (!data.success) {
                    console.error('Error en la lógica de negocio en login:', data.message);
                    return Promise.reject(new Error(data.message || 'Error de autenticación'));
                }
                return data.data;
            })
            .catch(error => {
                console.error('Error completo en login:', error);
                throw error;
            });
        }

        function register(name, email, password) {
            return fetch('/api/register', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify({ name, email, password })
            })
            .then(response => {
                if (!response.ok) {
                    return response.json().then(err => Promise.reject(err));
                }
                return response.json();
            })
            .then(data => {
                if (!data.success) {
                    return Promise.reject(new Error(data.message || 'Error de registro'));
                }
                return data.data;
            });
        }

        function logout() {
            return fetch('/api/logout', {
                method: 'POST'
            })
            .then(response => {
                if (!response.ok) {
                    return response.json().then(err => Promise.reject(err));
                }
                return response.json();
            })
            .then(data => {
                if (!data.success) {
                    return Promise.reject(new Error(data.message || 'Error al cerrar sesión'));
                }
                return data.data;
            });
        }

        function loadCurrentUser() {
            console.log('Cargando información del usuario actual...');
            return fetch('/api/me', {
                method: 'GET'
            })
            .then(response => {
                console.log('Respuesta de /api/me:', response.status, response.statusText);
                if (response.ok) {
                    return response.json();
                } else {
                    console.log('Respuesta no OK para /api/me:', response.status);
                    return { success: false, data: null };
                }
            })
            .then(data => {
                console.log('Datos recibidos de /api/me:', data);
                if (data.success && data.data) {
                    currentUser = data.data;
                    console.log('Usuario autenticado:', currentUser);
                    const authBtn = document.getElementById('authBtn');
                    if (authBtn) {
                        authBtn.textContent = 'Cerrar sesión';
                    }
                } else {
                    console.log('Usuario no autenticado o datos inválidos');
                }
            })
            .catch(error => {
                console.error('Error completo al cargar usuario actual:', error);
            });
        }

        function addToCart(productId, quantity) {
            console.log('Intentando agregar al carrito:', { producto_id: productId, cantidad: quantity });
            return fetch('/api/cart/add', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify({ producto_id: productId, cantidad: quantity })
            })
            .then(response => {
                console.log('Respuesta del servidor al agregar al carrito:', response.status, response.statusText);
                if (!response.ok) {
                    return response.json()
                        .then(err => {
                            console.error('Error del servidor al agregar al carrito:', err);
                            return Promise.reject(err);
                        })
                        .catch(jsonErr => {
                            console.error('Error al parsear respuesta de error:', jsonErr);
                            return Promise.reject(new Error('HTTP Error: ' + response.status + ' ' + response.statusText));
                        });
                }
                return response.json();
            })
            .then(data => {
                console.log('Datos recibidos al agregar al carrito:', data);
                if (!data.success) {
                    console.error('Error en la lógica de negocio al agregar al carrito:', data.message);
                    return Promise.reject(new Error(data.message || 'Error al agregar al carrito'));
                }
                updateCartCount(); // Actualizar el contador después de agregar exitosamente
                return data.data;
            })
            .catch(error => {
                console.error('Error completo al agregar al carrito:', error);
                throw error;
            });
        }

        function updateCartItem(productId, quantity) {
            return fetch('/api/cart/update', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify({ producto_id: productId, cantidad: quantity })
            })
            .then(response => {
                if (!response.ok) {
                    return response.json().then(err => Promise.reject(err));
                }
                return response.json();
            })
            .then(data => {
                if (!data.success) {
                    return Promise.reject(new Error(data.message || 'Error al actualizar carrito'));
                }
                return data.data;
            });
        }

        function removeFromCart(productId) {
            return fetch('/api/cart/remove', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify({ producto_id: productId })
            })
            .then(response => {
                if (!response.ok) {
                    return response.json().then(err => Promise.reject(err));
                }
                return response.json();
            })
            .then(data => {
                if (!data.success) {
                    return Promise.reject(new Error(data.message || 'Error al eliminar del carrito'));
                }
                return data.data;
            });
        }

        function loadCart() {
            console.log('loadCart: Solicitando datos del carrito desde /api/cart');
            return fetch('/api/cart', {
                method: 'GET'
            })
            .then(response => {
                console.log('loadCart: Respuesta recibida, status:', response.status);
                if (!response.ok) {
                    return response.json().then(err => {
                        console.error('loadCart: Error en la respuesta:', err);
                        return Promise.reject(err);
                    });
                }
                return response.json();
            })
            .then(data => {
                console.log('loadCart: Datos recibidos de la API:', data);
                if (!data.success) {
                    console.error('loadCart: Error lógico en la respuesta:', data.message);
                    return Promise.reject(new Error(data.message || 'Error al cargar carrito'));
                }
                console.log('loadCart: Devolviendo data:', data.data);
                return data.data;
            })
            .catch(error => {
                console.error('loadCart: Error completo:', error);
                throw error;
            });
        }

        function updateCartCount() {
            if (!cartCount) {
                cartCount = document.querySelector('.cart-count');
            }

            console.log('Actualizando contador de carrito. Usuario actual:', currentUser);
            if (currentUser && cartCount) {
                console.log('Usuario autenticado, cargando carrito...');
                loadCart()
                    .then(data => {
                        console.log('Datos del carrito recibidos:', data);
                        // Calculate total items in cart, checking if data.items is valid
                        let totalItems = 0;
                        if (data.items && Array.isArray(data.items)) {
                            console.log('Items en carrito:', data.items);
                            totalItems = data.items.reduce((sum, item) => sum + item.cantidad, 0);
                        } else {
                            console.warn('data.items is null or not an array, defaulting to 0');
                            totalItems = 0;
                        }
                        cartCount.textContent = totalItems;
                        console.log('Contador de carrito actualizado a:', totalItems);
                    })
                    .catch(error => {
                        console.error('Error updating cart count:', error);
                        cartCount.textContent = '0';
                    });
            } else if (cartCount) {
                console.log('Usuario no autenticado o cartCount no encontrado, estableciendo a 0');
                cartCount.textContent = '0';
            }
        }

        // Initialize the page after DOM is loaded
        document.addEventListener('DOMContentLoaded', function() {
            // Get cart count element
            cartCount = document.querySelector('.cart-count');

            // Load current user if available
            loadCurrentUser();

            // Update cart count based on user's cart
            updateCartCount();

            // Add to cart functionality
            const addToCartButtons = document.querySelectorAll('.btn-agregar-carrito');
            addToCartButtons.forEach(button => {
                button.addEventListener('click', function() {
                    console.log('Botón "Agregar al carrito" clickeado');
                    const productId = this.getAttribute('data-product-id');
                    const productName = this.getAttribute('data-product-name');
                    const productPrice = parseFloat(this.getAttribute('data-product-price'));

                    console.log('Datos del producto:', { productId, productName, productPrice });

                    // Check if user is authenticated
                    if (!currentUser) {
                        console.log('Usuario no autenticado, redirigiendo a login');
                        // Redirect to login or show message
                        alert('Por favor inicie sesión para agregar productos al carrito');
                        window.location.href = '/store#login';
                        return;
                    }

                    console.log('Usuario autenticado, intentando agregar al carrito');
                    // Add to cart via API
                    addToCart(productId, 1)
                        .then(() => {
                            console.log('Producto agregado exitosamente al carrito');
                            // Visual feedback
                            const originalText = this.textContent;
                            this.textContent = '✓';

                            setTimeout(() => {
                                this.textContent = originalText;
                            }, 1500);

                            console.log('Producto agregado al carrito:', productName, 'Precio:', productPrice);
                        })
                        .catch(error => {
                            console.error('Error al agregar al carrito en el manejador:', error);
                            alert('Error al agregar producto al carrito: ' + (error.message || 'Error desconocido'));
                        });
                });
            });

            // Category filtering + search functionality
            const categoryButtons = document.querySelectorAll('.category-btn');
            const products = document.querySelectorAll('.producto');
            const searchInput = document.getElementById('productSearch');

            let selectedCategory = 'all';
            let searchTerm = '';

            function updateProductVisibility() {
                const term = searchTerm.trim().toLowerCase();

                products.forEach(product => {
                    const productCategory = product.getAttribute('data-category');
                    const text = product.textContent.toLowerCase();

                    const matchesCategory = (selectedCategory === 'all' || productCategory === selectedCategory);
                    const matchesSearch = term === '' || text.includes(term);

                    if (matchesCategory && matchesSearch) {
                        product.style.display = 'block';
                    } else {
                        product.style.display = 'none';
                    }
                });
            }

            categoryButtons.forEach(button => {
                button.addEventListener('click', function() {
                    categoryButtons.forEach(btn => btn.classList.remove('active'));
                    this.classList.add('active');

                    selectedCategory = this.getAttribute('data-category') || 'all';
                    updateProductVisibility();
                });
            });

            if (searchInput) {
                searchInput.addEventListener('input', function() {
                    searchTerm = this.value || '';
                    updateProductVisibility();
                });
            }

            // User authentication functionality
            const authBtn = document.getElementById('authBtn');
            const dropdownMenu = document.getElementById('dropdownMenu');
            const loginBtn = document.getElementById('loginBtn');
            const registerBtn = document.getElementById('registerBtn');
            const loginModal = document.getElementById('loginModal');
            const registerModal = document.getElementById('registerModal');
            const closeLoginModal = document.getElementById('closeLoginModal');
            const closeRegisterModal = document.getElementById('closeRegisterModal');
            const cancelLoginBtn = document.getElementById('cancelLoginBtn');
            const cancelRegisterBtn = document.getElementById('cancelRegisterBtn');
            const loginForm = document.getElementById('loginForm');
            const registerForm = document.getElementById('registerForm');

            // Toggle dropdown menu
            authBtn.addEventListener('click', function(e) {
                e.stopPropagation();
                dropdownMenu.classList.toggle('show');
            });

            // Close dropdown when clicking outside
            document.addEventListener('click', function(e) {
                if (!authBtn.contains(e.target) && !dropdownMenu.contains(e.target)) {
                    dropdownMenu.classList.remove('show');
                }
            });

            // Open login modal
            loginBtn.addEventListener('click', function(e) {
                e.preventDefault();
                loginModal.classList.add('show');
                dropdownMenu.classList.remove('show');
            });

            // Open register modal
            registerBtn.addEventListener('click', function(e) {
                e.preventDefault();
                registerModal.classList.add('show');
                dropdownMenu.classList.remove('show');
            });

            // Auto-open modal based on URL hash
            if (window.location.hash === '#login') {
                setTimeout(() => {
                    loginModal.classList.add('show');
                }, 300); // Small delay to ensure page is loaded
            } else if (window.location.hash === '#register') {
                setTimeout(() => {
                    registerModal.classList.add('show');
                }, 300); // Small delay to ensure page is loaded
            }

            // Close modals
            function closeModals() {
                loginModal.classList.remove('show');
                registerModal.classList.remove('show');
            }

            closeLoginModal.addEventListener('click', closeModals);
            closeRegisterModal.addEventListener('click', closeModals);
            cancelLoginBtn.addEventListener('click', closeModals);
            cancelRegisterBtn.addEventListener('click', closeModals);

            // Close modal when clicking on overlay
            loginModal.addEventListener('click', function(e) {
                if (e.target === loginModal) {
                    closeModals();
                }
            });

            registerModal.addEventListener('click', function(e) {
                if (e.target === registerModal) {
                    closeModals();
                }
            });

            // Handle login form submission
            loginForm.addEventListener('submit', function(e) {
                e.preventDefault();
                const email = document.getElementById('loginEmail').value;
                const password = document.getElementById('loginPassword').value;

                // Call login API
                login(email, password)
                    .then(user => {
                        // Update UI for logged in user
                        currentUser = user;
                        authBtn.textContent = 'Cerrar sesión';
                        closeModals();
                        loginForm.reset();
                        updateCartCount();
                        alert('Inicio de sesión exitoso');
                    })
                    .catch(error => {
                        console.error('Login error:', error);
                        alert('Error en inicio de sesión: ' + error.message);
                    });
            });

            // Handle register form submission
            registerForm.addEventListener('submit', function(e) {
                e.preventDefault();
                const name = document.getElementById('registerName').value;
                const email = document.getElementById('registerEmail').value;
                const password = document.getElementById('registerPassword').value;

                // Call register API
                register(name, email, password)
                    .then(user => {
                        // Update UI for logged in user
                        currentUser = user;
                        authBtn.textContent = 'Cerrar sesión';
                        closeModals();
                        registerForm.reset();
                        updateCartCount();
                        alert('Registro exitoso');
                    })
                    .catch(error => {
                        console.error('Registration error:', error);
                        alert('Error en registro: ' + error.message);
                    });
            });

            // Logout functionality
            authBtn.addEventListener('click', function(e) {
                if (authBtn.textContent === 'Cerrar sesión') {
                    logout()
                        .then(() => {
                            currentUser = null;
                            authBtn.textContent = 'Iniciar sesión/Registrarse';
                            updateCartCount();
                            alert('Sesión cerrada exitosamente');
                        })
                        .catch(error => {
                            console.error('Logout error:', error);
                            alert('Error al cerrar sesión');
                        });
                }
            });

            // Cart update functionality for cart page
            const quantityInputs = document.querySelectorAll('.quantity-input');
            quantityInputs.forEach(input => {
                input.addEventListener('change', function() {
                    const productId = this.closest('.cart-item').getAttribute('data-product-id');
                    const newQuantity = parseInt(this.value);

                    if (newQuantity < 1) {
                        this.value = 1;
                        return;
                    }

                    if (currentUser) {
                        updateCartItem(productId, newQuantity)
                            .then(() => {
                                updateCartCount();
                            })
                            .catch(error => {
                                console.error('Error updating cart item:', error);
                                alert('Error al actualizar cantidad');
                            });
                    }
                });
            });

            const removeItemButtons = document.querySelectorAll('.remove-item-btn');
            removeItemButtons.forEach(button => {
                button.addEventListener('click', function() {
                    const productId = this.closest('.cart-item').getAttribute('data-product-id');

                    if (currentUser) {
                        removeFromCart(productId)
                            .then(() => {
                                // Remove item from UI and update count
                                this.closest('.cart-item').remove();
                                updateCartCount();
                            })
                            .catch(error => {
                                console.error('Error removing item:', error);
                                alert('Error al eliminar producto');
                            });
                    }
                });
            });
        });
`
