document.addEventListener('DOMContentLoaded', function () {
    const compileBtn = document.getElementById('compileBtn');
    const originalBtnContent = compileBtn.innerHTML; // Store original button content
    const codeEditor = document.getElementById('codeEditor');
    const previewContent = document.getElementById('previewContent');
    const lineNumbers = document.getElementById('lineNumbers');
    const examplesSelect = document.getElementById('examplesSelect');
    const assetsBtn = document.getElementById('assetsBtn');
    const assetsPanel = document.getElementById('assetsPanel');
    const closeAssetsBtn = document.getElementById('closeAssetsBtn');
    const assetFileInput = document.getElementById('assetFileInput');
    const uploadAssetBtn = document.getElementById('uploadAssetBtn');
    const assetsList = document.getElementById('assetsList');
    const splitDivider = document.getElementById('splitDivider');
    const editorPanel = document.getElementById('editorPanel');
    const previewPanel = document.getElementById('previewPanel');
    const editorPreviewContainer = document.getElementById('editorPreviewContainer');

    // Guardar el ejemplo base que viene en la plantilla
    const defaultExampleCode = codeEditor ? codeEditor.value : '';

    // Ejemplos predefinidos (versiones extendidas con más lógica de negocio)
    const examples = {
        fastfood: `tienda {
    config {
        nombre = "FastBurger Express" :)
        moneda = USD :)
        idioma = es :)
    }

    tema {
        colores {
            primario = #e74c3c :)
            secundario = #f1c40f :)
            fondo = #fffaf3 :)
            texto = #2c3e50 :)
            titulos = #c0392b :)
        }

        tipografia {
            titulos = sans_serif :)
            cuerpo = sans_serif :)
        }

        layout {
            estructura = grid_tres :)
            botones = redondeado :)
            alineacion = centro :)
        }
    }

    categoria "burgers" {
        nombre = "Hamburguesas" :)
        descripcion = "Hamburguesas jugosas hechas al momento" :)
        seo_titulo = "Hamburguesas | FastBurger Express" :)
        seo_tags = ["hamburguesa", "comida rápida", "burger"] :)
    }

    categoria "combos" {
        nombre = "Combos" :)
        descripcion = "Combos con papas y bebida incluida" :)
        seo_titulo = "Combos | FastBurger Express" :)
        seo_tags = ["combo", "papas", "bebida"] :)
    }

    categoria "promociones" {
        nombre = "Promociones del día" :)
        descripcion = "Ofertas limitadas, 2x1 y menús económicos" :)
        seo_titulo = "Promociones y descuentos | FastBurger Express" :)
        seo_tags = ["promocion", "descuento", "2x1", "oferta"] :)
    }

    producto "cheeseburger" {
        nombre = "Cheeseburger Clásica" :)
        descripcion = "Hamburguesa con queso cheddar, lechuga y tomate fresco" :)
        categoria = burgers :)
        imagen = "https://via.placeholder.com/300x200/e74c3c/ffffff?text=Cheeseburger" :)
        precio = 5.99 :)
        stock = 100 :)
        seo_titulo = "Cheeseburger Clásica | FastBurger" :)
        seo_tags = ["cheeseburger", "queso", "burgers"] :)
    }

    producto "doble-burger" {
        nombre = "Doble Burger XL" :)
        descripcion = "Doble carne a la parrilla con queso, tocino y salsa especial" :)
        categoria = burgers :)
        imagen = "https://via.placeholder.com/300x200/c0392b/ffffff?text=Doble+Burger+XL" :)
        precio = 8.99 :)
        stock = 60 :)
        seo_titulo = "Doble Burger XL | FastBurger" :)
        seo_tags = ["hamburguesa doble", "premium", "parrilla"] :)
    }

    producto "combo-familiar" {
        nombre = "Combo Familiar 4x" :)
        descripcion = "4 hamburguesas clásicas, 2 papas grandes y 4 bebidas" :)
        categoria = combos :)
        imagen = "https://via.placeholder.com/300x200/f1c40f/ffffff?text=Combo+Familiar" :)
        precio = 24.99 :)
        stock = 40 :)
        seo_titulo = "Combo Familiar | FastBurger" :)
        seo_tags = ["combo", "familia", "comida rápida"] :)
    }

    producto "combo-2x1" {
        nombre = "Promo 2x1 Burger + Refresco" :)
        descripcion = "Lleva 2 hamburguesas sencillas y paga solo 1. Válido de lunes a jueves" :)
        categoria = promociones :)
        imagen = "https://via.placeholder.com/300x200/f39c12/ffffff?text=2x1" :)
        precio = 6.50 :)
        stock = 80 :)
        seo_titulo = "2x1 en hamburguesas | FastBurger" :)
        seo_tags = ["2x1", "promocion", "descuento"] :)
    }

    producto "kids-meal" {
        nombre = "Menú Infantil con Juguete" :)
        descripcion = "Mini hamburguesa, papas pequeñas, bebida y juguete sorpresa" :)
        categoria = combos :)
        imagen = "https://via.placeholder.com/300x200/3498db/ffffff?text=Kids+Meal" :)
        precio = 4.99 :)
        stock = 70 :)
        seo_titulo = "Menú infantil | FastBurger" :)
        seo_tags = ["niños", "menú infantil", "juguete"] :)
    }
}`,
        clothing: `tienda {
    config {
        nombre = "Urban Outfit Street" :)
        moneda = USD :)
        idioma = es :)
    }

    tema {
        colores {
            primario = #2c3e50 :)
            secundario = #e67e22 :)
            fondo = #f7f9fa :)
            texto = #2c3e50 :)
            titulos = #1a252f :)
        }

        tipografia {
            titulos = sans_serif :)
            cuerpo = sans_serif :)
        }

        layout {
            estructura = grid_cuatro :)
            botones = redondeado :)
            alineacion = centro :)
        }
    }

    categoria "hombres" {
        nombre = "Hombre" :)
        descripcion = "Moda urbana para hombre" :)
        seo_titulo = "Ropa para hombre | Urban Outfit Street" :)
        seo_tags = ["hombre", "urbano", "moda"] :)
    }

    categoria "mujeres" {
        nombre = "Mujer" :)
        descripcion = "Ropa y accesorios para mujer" :)
        seo_titulo = "Ropa para mujer | Urban Outfit Street" :)
        seo_tags = ["mujer", "moda", "street"] :)
    }

    categoria "ofertas" {
        nombre = "Ofertas y Outlet" :)
        descripcion = "Prendas con hasta 50% de descuento" :)
        seo_titulo = "Ofertas de ropa | Urban Outfit Street" :)
        seo_tags = ["descuento", "oferta", "outlet"] :)
    }

    producto "camiseta-oversize" {
        nombre = "Camiseta Oversize Negra" :)
        descripcion = "Camiseta de algodón 100% corte oversize, ideal para streetwear" :)
        categoria = hombres :)
        imagen = "https://via.placeholder.com/300x200/2c3e50/ffffff?text=Camiseta" :)
        precio = 19.99 :)
        stock = 80 :)
        seo_titulo = "Camiseta Oversize Negra | Urban Outfit" :)
        seo_tags = ["camiseta", "oversize", "streetwear"] :)
    }

    producto "jeans-momfit" {
        nombre = "Jeans Mom Fit Azul" :)
        descripcion = "Jeans de tiro alto estilo mom fit con lavado medio" :)
        categoria = mujeres :)
        imagen = "https://via.placeholder.com/300x200/e67e22/ffffff?text=Jeans" :)
        precio = 39.99 :)
        stock = 60 :)
        seo_titulo = "Jeans Mom Fit | Urban Outfit" :)
        seo_tags = ["jeans", "mujer", "denim"] :)
    }

    producto "hoodie-unisex" {
        nombre = "Hoodie Unisex Logo Street" :)
        descripcion = "Sudadera con capucha unisex, interior afelpado y logo bordado" :)
        categoria = hombres :)
        imagen = "https://via.placeholder.com/300x200/34495e/ffffff?text=Hoodie" :)
        precio = 49.99 :)
        stock = 50 :)
        seo_titulo = "Hoodie Unisex | Urban Outfit" :)
        seo_tags = ["hoodie", "sudadera", "unisex"] :)
    }

    producto "pack-basicos" {
        nombre = "Pack 3 Camisetas Básicas" :)
        descripcion = "Pack de 3 camisetas lisas (blanco, negro, gris) con 20% de descuento" :)
        categoria = ofertas :)
        imagen = "https://via.placeholder.com/300x200/95a5a6/ffffff?text=Pack+3x" :)
        precio = 24.99 :)
        stock = 40 :)
        seo_titulo = "Pack camisetas básicas 3x | Urban Outfit" :)
        seo_tags = ["pack", "descuento", "básicos"] :)
    }

    producto "vestido-verano" {
        nombre = "Vestido de Verano Floral" :)
        descripcion = "Vestido ligero con estampado floral, ideal para clima cálido" :)
        categoria = mujeres :)
        imagen = "https://via.placeholder.com/300x200/f1c40f/ffffff?text=Vestido" :)
        precio = 44.99 :)
        stock = 35 :)
        seo_titulo = "Vestido de verano floral | Urban Outfit" :)
        seo_tags = ["vestido", "verano", "floral"] :)
    }
}`,
        tech: `tienda {
    config {
        nombre = "TechNova Store" :)
        moneda = USD :)
        idioma = es :)
    }

    tema {
        colores {
            primario = #2980b9 :)
            secundario = #8e44ad :)
            fondo = #f4f6f7 :)
            texto = #2c3e50 :)
            titulos = #1b4f72 :)
        }

        tipografia {
            titulos = sans_serif :)
            cuerpo = sans_serif :)
        }

        layout {
            estructura = grid_tres :)
            botones = cuadrado :)
            alineacion = centro :)
        }
    }

    categoria "smartphones" {
        nombre = "Smartphones" :)
        descripcion = "Últimos modelos de teléfonos inteligentes" :)
        seo_titulo = "Smartphones | TechNova" :)
        seo_tags = ["smartphone", "teléfono", "móvil"] :)
    }

    categoria "laptops" {
        nombre = "Laptops" :)
        descripcion = "Portátiles para trabajo y gaming" :)
        seo_titulo = "Laptops | TechNova" :)
        seo_tags = ["laptop", "notebook", "computadora"] :)
    }

    categoria "accesorios" {
        nombre = "Accesorios" :)
        descripcion = "Audífonos, cargadores, teclados y más" :)
        seo_titulo = "Accesorios de tecnología | TechNova" :)
        seo_tags = ["accesorios", "gadgets"] :)
    }

    categoria "ofertas" {
        nombre = "Ofertas y Bundles" :)
        descripcion = "Bundles con descuento y productos en promoción" :)
        seo_titulo = "Ofertas en tecnología | TechNova" :)
        seo_tags = ["bundle", "descuento", "promo"] :)
    }

    producto "smartphone-pro" {
        nombre = "Smartphone Pro X" :)
        descripcion = "Pantalla OLED 6.5\", 256GB, cámara triple con modo nocturno" :)
        categoria = smartphones :)
        imagen = "https://via.placeholder.com/300x200/2980b9/ffffff?text=Smartphone+Pro" :)
        precio = 899.99 :)
        stock = 30 :)
        seo_titulo = "Smartphone Pro X | TechNova" :)
        seo_tags = ["smartphone", "alta gama", "tecnología"] :)
    }

    producto "smartphone-lite" {
        nombre = "Smartphone Lite 5G" :)
        descripcion = "Teléfono 5G de gama media con batería de larga duración" :)
        categoria = smartphones :)
        imagen = "https://via.placeholder.com/300x200/1abc9c/ffffff?text=Lite+5G" :)
        precio = 399.99 :)
        stock = 80 :)
        seo_titulo = "Smartphone Lite 5G | TechNova" :)
        seo_tags = ["5G", "gama media", "batería"] :)
    }

    producto "laptop-ultrabook" {
        nombre = "Ultrabook Air 14" :)
        descripcion = "Procesador i7, 16GB RAM, SSD 512GB, peso ultra ligero" :)
        categoria = laptops :)
        imagen = "https://via.placeholder.com/300x200/8e44ad/ffffff?text=Ultrabook" :)
        precio = 1299.99 :)
        stock = 15 :)
        seo_titulo = "Ultrabook Air 14 | TechNova" :)
        seo_tags = ["laptop", "ultrabook", "productividad"] :)
    }

    producto "laptop-gamer" {
        nombre = "Gaming Beast 17" :)
        descripcion = "Laptop gamer con GPU dedicada y pantalla 144Hz" :)
        categoria = laptops :)
        imagen = "https://via.placeholder.com/300x200/9b59b6/ffffff?text=Gaming" :)
        precio = 1799.99 :)
        stock = 10 :)
        seo_titulo = "Laptop gamer 144Hz | TechNova" :)
        seo_tags = ["gaming", "144hz", "gpu"] :)
    }

    producto "bundle-homeoffice" {
        nombre = "Bundle Home Office" :)
        descripcion = "Laptop básica + monitor 24\" + teclado + mouse con 15% de descuento" :)
        categoria = ofertas :)
        imagen = "https://via.placeholder.com/300x200/34495e/ffffff?text=Home+Office" :)
        precio = 1099.99 :)
        stock = 25 :)
        seo_titulo = "Bundle Home Office | TechNova" :)
        seo_tags = ["bundle", "home office", "descuento"] :)
    }

    producto "headphones-anc" {
        nombre = "Auriculares ANC Pro" :)
        descripcion = "Auriculares inalámbricos con cancelación activa de ruido" :)
        categoria = accesorios :)
        imagen = "https://via.placeholder.com/300x200/2ecc71/ffffff?text=ANC+Pro" :)
        precio = 199.99 :)
        stock = 50 :)
        seo_titulo = "Auriculares ANC Pro | TechNova" :)
        seo_tags = ["audifonos", "cancelacion de ruido", "bluetooth"] :)
    }
}`,
        supermarket: `tienda {
    config {
        nombre = "SuperMarket Plus" :)
        moneda = USD :)
        idioma = es :)
    }

    tema {
        colores {
            primario = #27ae60 :)
            secundario = #f39c12 :)
            fondo = #fdfefe :)
            texto = #2c3e50 :)
            titulos = #196f3d :)
        }

        tipografia {
            titulos = sans_serif :)
            cuerpo = sans_serif :)
        }

        layout {
            estructura = grid_cuatro :)
            botones = redondeado :)
            alineacion = centro :)
        }
    }

    categoria "frutas" {
        nombre = "Frutas y Verduras" :)
        descripcion = "Productos frescos todos los días" :)
        seo_titulo = "Frutas y Verduras | SuperMarket Plus" :)
        seo_tags = ["frutas", "verduras", "fresco"] :)
    }

    categoria "limpieza" {
        nombre = "Limpieza" :)
        descripcion = "Productos de limpieza para el hogar" :)
        seo_titulo = "Productos de limpieza | SuperMarket Plus" :)
        seo_tags = ["limpieza", "hogar", "detergente"] :)
    }

    categoria "despensa" {
        nombre = "Despensa" :)
        descripcion = "Alimentos no perecederos" :)
        seo_titulo = "Despensa | SuperMarket Plus" :)
        seo_tags = ["despensa", "enlatados", "granos"] :)
    }

    categoria "promociones" {
        nombre = "Promociones de la semana" :)
        descripcion = "Combos y productos con precio especial" :)
        seo_titulo = "Promociones de supermercado | SuperMarket Plus" :)
        seo_tags = ["promocion", "oferta", "supermercado"] :)
    }

    producto "manzanas-rojas" {
        nombre = "Manzanas Rojas (1kg)" :)
        descripcion = "Manzanas rojas frescas por kilo, ideales para snacks saludables" :)
        categoria = frutas :)
        imagen = "https://via.placeholder.com/300x200/27ae60/ffffff?text=Manzanas" :)
        precio = 2.49 :)
        stock = 200 :)
        seo_titulo = "Manzanas Rojas | SuperMarket Plus" :)
        seo_tags = ["manzanas", "frutas", "fresco"] :)
    }

    producto "mix-ensalada" {
        nombre = "Mix para Ensalada" :)
        descripcion = "Lechuga, zanahoria, tomate cherry y pepino listos para servir" :)
        categoria = frutas :)
        imagen = "https://via.placeholder.com/300x200/2ecc71/ffffff?text=Ensalada" :)
        precio = 3.99 :)
        stock = 120 :)
        seo_titulo = "Mix para ensalada fresca | SuperMarket Plus" :)
        seo_tags = ["ensalada", "vegetales", "listo para comer"] :)
    }

    producto "detergente-liquido" {
        nombre = "Detergente Líquido 3L" :)
        descripcion = "Detergente para ropa, aroma fresco, rendimiento hasta 60 lavadas" :)
        categoria = limpieza :)
        imagen = "https://via.placeholder.com/300x200/f39c12/ffffff?text=Detergente" :)
        precio = 5.99 :)
        stock = 80 :)
        seo_titulo = "Detergente Líquido | SuperMarket Plus" :)
        seo_tags = ["detergente", "limpieza", "ropa"] :)
    }

    producto "limpiador-multisuperficie" {
        nombre = "Limpiador Multisuperficie 1L" :)
        descripcion = "Limpia pisos y superficies dejando aroma cítrico" :)
        categoria = limpieza :)
        imagen = "https://via.placeholder.com/300x200/f1c40f/ffffff?text=Multiuso" :)
        precio = 3.49 :)
        stock = 90 :)
        seo_titulo = "Limpiador multisuperficie | SuperMarket Plus" :)
        seo_tags = ["limpiador", "multisuperficie", "hogar"] :)
    }

    producto "arroz-1kg" {
        nombre = "Arroz Blanco 1kg" :)
        descripcion = "Arroz de grano largo, ideal para acompañar cualquier plato" :)
        categoria = despensa :)
        imagen = "https://via.placeholder.com/300x200/95a5a6/ffffff?text=Arroz" :)
        precio = 1.49 :)
        stock = 300 :)
        seo_titulo = "Arroz Blanco | SuperMarket Plus" :)
        seo_tags = ["arroz", "granos", "despensa"] :)
    }

    producto "pack-desayuno" {
        nombre = "Pack Desayuno Ahorro" :)
        descripcion = "Incluye café molido, pan de molde y mermelada con 10% de descuento" :)
        categoria = promociones :)
        imagen = "https://via.placeholder.com/300x200/d35400/ffffff?text=Desayuno" :)
        precio = 6.99 :)
        stock = 60 :)
        seo_titulo = "Pack desayuno ahorro | SuperMarket Plus" :)
        seo_tags = ["pack", "descuento", "desayuno"] :)
    }

    producto "combo-semana" {
        nombre = "Combo Semana Saludable" :)
        descripcion = "Selección de frutas, verduras y granos integrales a precio especial" :)
        categoria = promociones :)
        imagen = "https://via.placeholder.com/300x200/16a085/ffffff?text=Semana+Fit" :)
        precio = 19.99 :)
        stock = 40 :)
        seo_titulo = "Combo semana saludable | SuperMarket Plus" :)
        seo_tags = ["saludable", "promo", "semana"] :)
    }
}`
    };

    function updateLineNumbers() {
        if (!lineNumbers || !codeEditor) return;
        const lines = codeEditor.value.split('\n').length;
        let html = '';
        for (let i = 1; i <= lines; i++) {
            html += `<div>${i}</div>`;
        }
        lineNumbers.innerHTML = html;
    }

    updateLineNumbers();

    // === Split resizable entre editor y previsualización ===
    if (splitDivider && editorPanel && previewPanel && editorPreviewContainer) {
        let isDragging = false;

        splitDivider.addEventListener('mousedown', (e) => {
            isDragging = true;
            document.body.style.cursor = 'col-resize';
            e.preventDefault();
        });

        window.addEventListener('mouseup', () => {
            if (!isDragging) return;
            isDragging = false;
            document.body.style.cursor = '';
        });

        window.addEventListener('mousemove', (e) => {
            if (!isDragging) return;

            const rect = editorPreviewContainer.getBoundingClientRect();
            const minWidth = 260; // mínimo para cada panel
            let offsetX = e.clientX - rect.left;

            if (offsetX < minWidth) offsetX = minWidth;
            if (offsetX > rect.width - minWidth) offsetX = rect.width - minWidth;

            const editorWidthPercent = (offsetX / rect.width) * 100;
            const previewWidthPercent = 100 - editorWidthPercent;

            editorPanel.style.flexBasis = editorWidthPercent + '%';
            previewPanel.style.flexBasis = previewWidthPercent + '%';
        });
    }

    // === Gestión de assets (imágenes) ===
    function toggleAssetsPanel(open) {
        if (!assetsPanel) return;
        if (open) {
            assetsPanel.classList.add('open');
            loadAssets();
        } else {
            assetsPanel.classList.remove('open');
        }
    }

    function loadAssets() {
        if (!assetsList) return;
        assetsList.innerHTML = '<small>Cargando imágenes...</small>';

        fetch('/api/assets')
            .then(res => res.json())
            .then(data => {
                if (!data.success || !Array.isArray(data.data)) {
                    assetsList.innerHTML = '<small>No se pudieron cargar las imágenes.</small>';
                    return;
                }

                const assets = data.data;
                if (assets.length === 0) {
                    assetsList.innerHTML = '<small>Aún no has subido imágenes.</small>';
                    return;
                }

                assetsList.innerHTML = '';
                assets.forEach(asset => {
                    const item = document.createElement('div');
                    item.className = 'asset-item';

                    const path = asset.url;

                    item.innerHTML = `
                        <img src="${path}" alt="${asset.name}" class="asset-thumb" loading="lazy" />
                        <div>
                            <div class="asset-name">${asset.name}</div>
                            <div class="asset-path">${path}</div>
                            <div style="margin-top: 4px; display:flex; gap:6px;">
                                <button class="btn-small btn-copy-path" data-path="${path}">Copiar</button>
                            </div>
                        </div>
                    `;

                    assetsList.appendChild(item);
                });

                // Agregar listeners a botones Copiar
                assetsList.querySelectorAll('.btn-copy-path').forEach(btn => {
                    btn.addEventListener('click', () => {
                        const path = btn.getAttribute('data-path');
                        // const line = `imagen = "${path}" :)`; // Ya no insertamos en el editor

                        if (navigator.clipboard) {
                            navigator.clipboard.writeText(path).then(() => {
                                // Feedback visual
                                const originalText = btn.textContent;
                                btn.textContent = '¡Copiado!';
                                btn.classList.add('btn-success'); // Opcional: añadir clase de éxito si existe o estilo inline

                                setTimeout(() => {
                                    btn.textContent = originalText;
                                    btn.classList.remove('btn-success');
                                }, 2000);
                            }).catch(err => {
                                console.error('Error al copiar al portapapeles:', err);
                                alert('No se pudo copiar al portapapeles');
                            });
                        } else {
                            // Fallback para navegadores antiguos o contextos no seguros
                            alert('Tu navegador no soporta copiado automático. Ruta: ' + path);
                        }
                    });
                });
            })
            .catch(() => {
                assetsList.innerHTML = '<small>Error al cargar las imágenes.</small>';
            });
    }

    function uploadAsset() {
        if (!assetFileInput || !assetFileInput.files || assetFileInput.files.length === 0) {
            alert('Selecciona un archivo de imagen primero.');
            return;
        }

        const file = assetFileInput.files[0];
        const formData = new FormData();
        formData.append('file', file);

        uploadAssetBtn.disabled = true;
        uploadAssetBtn.textContent = 'Subiendo...';

        fetch('/api/assets/upload', {
            method: 'POST',
            body: formData
        })
            .then(res => res.json())
            .then(data => {
                if (!data.success) {
                    alert(data.message || 'Error al subir imagen');
                    return;
                }
                assetFileInput.value = '';
                loadAssets();
            })
            .catch(err => {
                alert('Error al subir imagen: ' + (err.message || err));
            })
            .finally(() => {
                uploadAssetBtn.disabled = false;
                uploadAssetBtn.textContent = 'Subir imagen';
            });
    }

    if (assetsBtn) {
        assetsBtn.addEventListener('click', () => toggleAssetsPanel(true));
    }
    if (closeAssetsBtn) {
        closeAssetsBtn.addEventListener('click', () => toggleAssetsPanel(false));
    }
    if (uploadAssetBtn) {
        uploadAssetBtn.addEventListener('click', uploadAsset);
    }

    // Cambio de ejemplos desde el menú desplegable
    if (examplesSelect && codeEditor) {
        examplesSelect.addEventListener('change', function () {
            const key = this.value;

            if (key === 'default') {
                codeEditor.value = defaultExampleCode;
                updateLineNumbers();
                codeEditor.scrollTop = 0;
                return;
            }

            // Cargar SIEMPRE el ejemplo desde el backend
            fetch(`/examples?type=${encodeURIComponent(key)}`)
                .then(response => {
                    if (!response.ok) {
                        throw new Error('Error al cargar ejemplo desde el servidor');
                    }
                    return response.text();
                })
                .then(text => {
                    // Mostrar exactamente el contenido del archivo .str externo
                    codeEditor.value = text;
                    updateLineNumbers();
                    codeEditor.scrollTop = 0;
                })
                .catch((err) => {
                    // No usar ejemplos embebidos: avisar del error y mantener el código actual
                    console.error('No se pudo cargar el ejemplo desde /examples:', err);
                    alert('No se pudo cargar el ejemplo desde el servidor. Revisa que el backend esté corriendo.');
                });
        });
    }

    codeEditor.addEventListener('input', function () {
        updateLineNumbers();
    });

    codeEditor.addEventListener('scroll', function () {
        if (!lineNumbers) return;
        lineNumbers.scrollTop = codeEditor.scrollTop;
    });

    // Hacer que el scroll con la rueda del mouse sobre la columna de números
    // mueva el código y mantenga ambos sincronizados
    if (lineNumbers) {
        lineNumbers.addEventListener('wheel', function (e) {
            e.preventDefault();
            codeEditor.scrollTop += e.deltaY;
            lineNumbers.scrollTop = codeEditor.scrollTop;
        });
    }

    compileBtn.addEventListener('click', compileAndRun);

    // Botón para ver la tienda compilada en otra ventana/pestaña completa
    const viewFullPageBtn = document.getElementById('viewFullPageBtn');
    if (viewFullPageBtn) {
        viewFullPageBtn.addEventListener('click', function () {
            // Abre la ruta /store, que siempre muestra la última tienda compilada
            window.open('/store', '_blank');
        });
    }

    // Add event listener for download button
    const downloadBtn = document.getElementById('downloadBtn');
    if (downloadBtn) {
        downloadBtn.addEventListener('click', function () {
            // Trigger download of ZIP file
            window.location.href = '/api/download-zip';
        });
    }

    // Error panel functionality
    const errorPanel = document.getElementById('errorPanel');
    const errorContent = document.getElementById('errorContent');
    const closeErrorBtn = document.getElementById('closeErrorBtn');

    if (closeErrorBtn) {
        closeErrorBtn.addEventListener('click', function () {
            errorPanel.classList.add('hidden');
        });
    }

    function displayErrors(errors) {
        if (!errors || errors.length === 0) return;

        const timestamp = new Date().toLocaleTimeString();

        errors.forEach(err => {
            // Intentar extraer número de línea del mensaje si no viene en err.line
            let lineInfo = err.line;
            if (!lineInfo && typeof err.message === 'string') {
                const match = err.message.match(/L[íi]nea\s*(\d+)/i);
                if (match && match[1]) {
                    lineInfo = parseInt(match[1], 10);
                }
            }

            const item = document.createElement('div');
            item.className = 'error-item';
            item.innerHTML = `
                <div class="error-type">${err.type || 'error'} - ${timestamp}</div>
                <div class="error-message">${err.message}</div>
                ${lineInfo ? `<div class="error-line">Línea: ${lineInfo}</div>` : ''}
            `;
            errorContent.appendChild(item);
        });

        errorPanel.classList.remove('hidden');
    }

    function hideErrors() {
        errorPanel.classList.add('hidden');
    }

    function executeEmbeddedScripts(container) {
        if (!container) return;

        // Soporta tanto Document (iframe.contentDocument) como Element
        const doc = container.nodeType === 9 /* DOCUMENT_NODE */
            ? container
            : container.ownerDocument;

        if (!doc) return;

        const scripts = Array.from(container.querySelectorAll('script'));

        function processScript(index = 0) {
            if (index >= scripts.length) return;

            const oldScript = scripts[index];
            const newScript = doc.createElement('script');

            // Copiar todos los atributos (src, type, etc.)
            Array.from(oldScript.attributes).forEach(attr => {
                newScript.setAttribute(attr.name, attr.value);
            });

            // Scripts inline
            if (!oldScript.src) {
                try {
                    newScript.textContent = oldScript.textContent;

                    if (oldScript.parentNode) {
                        oldScript.parentNode.replaceChild(newScript, oldScript);
                    } else if (container.appendChild) {
                        container.appendChild(newScript);
                    } else {
                        doc.body.appendChild(newScript);
                    }

                    setTimeout(() => processScript(index + 1), 0);
                } catch (e) {
                    console.error('Error ejecutando script embebido:', e);
                    processScript(index + 1);
                }
            } else {
                // Scripts externos: continuar al cargar o fallar
                newScript.onload = newScript.onerror = () => processScript(index + 1);

                if (oldScript.parentNode) {
                    oldScript.parentNode.replaceChild(newScript, oldScript);
                } else if (container.appendChild) {
                    container.appendChild(newScript);
                } else {
                    doc.body.appendChild(newScript);
                }
            }
        }

        processScript(0);
    }

    function compileAndRun() {
        const code = codeEditor.value.trim();

        if (!code) {
            displayErrors([{ type: 'advertencia', message: 'El código está vacío' }]);
            return;
        }

        // Hide previous errors
        hideErrors();

        // Update button text for Carbon styling
        compileBtn.innerHTML = '<span class="bx--btn__icon"><svg width="16" height="16" viewBox="0 0 16 16" fill="none" xmlns="http://www.w3.org/2000/svg"><path d="M6 12L6 8 2 8 8 2 14 8 10 8 10 12 6 12z" fill="currentColor"/></svg>Compilando...';
        compileBtn.disabled = true;

        fetch('/compile', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/x-www-form-urlencoded',
            },
            body: `code=${encodeURIComponent(code)}`
        })
            .then(response => {
                // Try to parse as JSON first
                return response.text().then(text => {
                    try {
                        const json = JSON.parse(text);
                        return { ok: response.ok, data: json, isJson: true };
                    } catch (e) {
                        return { ok: response.ok, data: text, isJson: false };
                    }
                });
            })
            .then(result => {
                if (!result.ok) {
                    if (result.isJson && result.data.errors) {
                        displayErrors(result.data.errors);
                    } else {
                        displayErrors([{
                            type: 'error',
                            message: result.isJson ? result.data.message : result.data
                        }]);
                    }
                    previewContent.innerHTML = `
                    <div class="placeholder">
                        <h3>Error al compilar</h3>
                        <p>Revisa los errores mostrados arriba.</p>
                    </div>
                `;
                } else {
                    // Success - show HTML in iframe
                    const html = result.isJson ? result.data.html : result.data;

                    // Create or get the preview iframe
                    let iframe = previewContent.querySelector('iframe');
                    if (!iframe) {
                        iframe = document.createElement('iframe');
                        iframe.style.width = '100%';
                        iframe.style.height = '100%';
                        iframe.style.border = 'none';
                        iframe.style.overflow = 'auto';
                        iframe.sandbox = 'allow-same-origin allow-scripts allow-forms allow-popups allow-modals';
                        previewContent.innerHTML = '';
                        previewContent.style.overflow = 'hidden'; // Prevent double scrollbars
                        previewContent.appendChild(iframe);
                    }

                    // Write the HTML to the iframe
                    const iframeDoc = iframe.contentWindow.document;
                    iframeDoc.open();
                    iframeDoc.write(html);
                    iframeDoc.close();

                    // Add styles to make the iframe content fill the container
                    const style = document.createElement('style');
                    style.textContent = `
                        html, body {
                            height: 100%;
                            margin: 0;
                            padding: 0;
                            overflow: auto;
                        }
                        body {
                            padding: 1rem;
                        }
                    `;
                    iframeDoc.head.appendChild(style);

                    // Execute any scripts in the iframe
                    executeEmbeddedScripts(iframe.contentDocument);
                }
            })
            .catch(error => {
                displayErrors([{
                    type: 'sistema',
                    message: `Error de conexión: ${error.message}`
                }]);
                previewContent.innerHTML = `
                <div class="placeholder">
                    <h3>Error de red</h3>
                    <p>No se pudo conectar con el servidor.</p>
                </div>
            `;
            })
            .finally(() => {
                // Restore original button text
                compileBtn.innerHTML = originalBtnContent;
                compileBtn.disabled = false;
            });
    }

    // Initialize Carbon components
    if (window.CarbonComponents) {
        CarbonComponents.init();
    }
});

// === AI Chat Panel Functionality ===
const aiChatPanel = document.getElementById('aiChatPanel');
const aiChatContent = document.getElementById('aiChatContent');
const aiChatInput = document.getElementById('aiChatInput');
const aiChatSendBtn = document.getElementById('aiChatSendBtn');
const closeAIChatBtn = document.getElementById('closeAIChatBtn');
const aiChatBtnIcon = document.getElementById('aiChatBtnIcon');

// Toggle AI chat panel
function toggleAIChatPanel(open) {
    if (!aiChatPanel) return;
    if (open) {
        aiChatPanel.classList.add('open');
    } else {
        aiChatPanel.classList.remove('open');
    }
}

// Add message to chat
function addMessageToChat(content, isUser = false) {
    if (!aiChatContent) return;

    const messageDiv = document.createElement('div');
    messageDiv.className = isUser ? 'user-message' : 'ai-message';
    messageDiv.textContent = content;

    aiChatContent.appendChild(messageDiv);

    // Scroll to bottom
    aiChatContent.scrollTop = aiChatContent.scrollHeight;
}

// Send user message to AI backend
async function sendMessageToAI(message) {
    // Show loading state
    aiChatBtnIcon.textContent = '⏳';
    aiChatSendBtn.disabled = true;

    try {
        // Get the current code in the editor
        const currentCode = codeEditor.value;

        // Send request to our backend AI endpoint
        const response = await fetch('/api/ai', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                message: message,
                code: currentCode
            })
        });

        if (!response.ok) {
            const errorData = await response.json();
            throw new Error(errorData.message || `Error de servidor: ${response.status}`);
        }

        const data = await response.json();
        return data.data.response;
    } catch (error) {
        console.error('Error calling AI backend:', error);
        return `Lo siento, hubo un error al procesar tu solicitud: ${error.message}`;
    } finally {
        // Restore button state
        aiChatBtnIcon.textContent = '➤';
        aiChatSendBtn.disabled = false;
    }
}

// Send a message to AI specifically requesting code changes
async function requestCodeChangeToAI(instruction) {
    // Show loading state
    aiChatBtnIcon.textContent = '⏳';
    aiChatSendBtn.disabled = true;

    try {
        // Get the current code in the editor
        const currentCode = codeEditor.value;

        // Send request to our backend AI endpoint with specific instruction to modify code
        const response = await fetch('/api/ai', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                message: `Por favor, modifica el siguiente código según esta instrucción: ${instruction}. Devuelve SOLO el código modificado, sin explicaciones adicionales, y preserva el formato original lo más posible: ${currentCode}`,
                code: currentCode
            })
        });

        if (!response.ok) {
            const errorData = await response.json();
            throw new Error(errorData.message || `Error de servidor: ${response.status}`);
        }

        const data = await response.json();
        return data.data.response;
    } catch (error) {
        console.error('Error calling AI backend for code change:', error);
        return `Lo siento, hubo un error al procesar tu solicitud: ${error.message}`;
    } finally {
        // Restore button state
        aiChatBtnIcon.textContent = '➤';
        aiChatSendBtn.disabled = false;
    }
}

// Handle AI chat message submission
async function handleAIChatMessage() {
    const message = aiChatInput.value.trim();
    if (!message) return;

    // Check if the message is a request to modify the code
    const isCodeModificationRequest =
        message.toLowerCase().includes("cambia") ||
        message.toLowerCase().includes("modifica") ||
        message.toLowerCase().includes("agrega") ||
        message.toLowerCase().includes("añade") ||
        message.toLowerCase().includes("inserta") ||
        message.toLowerCase().includes("edita") ||
        message.toLowerCase().includes("actualiza") ||
        message.toLowerCase().includes("reemplaza");

    if (isCodeModificationRequest) {
        // It's a code modification request
        await handleCodeModificationRequest(message);
    } else {
        // Regular message, get response and add to chat
        // Add user message to chat
        addMessageToChat(message, true);

        // Clear input
        aiChatInput.value = '';

        // Get and add AI response
        const aiResponse = await sendMessageToAI(message);
        addMessageToChat(aiResponse, false);
    }
}

// Handle code modification request
async function handleCodeModificationRequest(instruction) {
    // Add user instruction to chat
    addMessageToChat(`Instrucción de modificación: ${instruction}`, true);

    // Clear input
    aiChatInput.value = '';

    // Show that the code is being modified
    addMessageToChat("La IA está modificando tu código...", false);

    // Request code change from AI
    const modifiedCode = await requestCodeChangeToAI(instruction);

    // Update the editor with the modified code
    if (modifiedCode && !modifiedCode.includes("Lo siento, hubo un error")) {
        // Update the editor
        codeEditor.value = modifiedCode;
        updateLineNumbers();  // Update line numbers after code change

        // Add success message to chat
        addMessageToChat("✅ Código actualizado por la IA. Revisa los cambios en el editor.", false);
    } else {
        // Add error message to chat
        addMessageToChat(modifiedCode, false);
    }
}

// Event listeners for AI chat
if (aiChatSendBtn) {
    aiChatSendBtn.addEventListener('click', handleAIChatMessage);
}

if (aiChatInput) {
    aiChatInput.addEventListener('keypress', (e) => {
        if (e.key === 'Enter' && !e.shiftKey) {
            e.preventDefault();
            handleAIChatMessage();
        }
    });
}

if (closeAIChatBtn) {
    closeAIChatBtn.addEventListener('click', () => toggleAIChatPanel(false));
}

// Add a button to open AI chat panel
// We'll add it near the other buttons in the header
const headerDiv = document.querySelector('.header div:last-child');
if (headerDiv) {
    const aiChatBtn = document.createElement('button');
    aiChatBtn.id = 'aiChatBtn';
    aiChatBtn.type = 'button';
    aiChatBtn.className = 'btn-main btn-neutral';
    aiChatBtn.innerHTML = '🤖 IA';
    aiChatBtn.title = 'Asistente de IA para editar código';

    aiChatBtn.addEventListener('click', () => toggleAIChatPanel(true));

    // Insert before the compile button
    const compileBtn = document.getElementById('compileBtn');
    if (compileBtn && compileBtn.parentNode) {
        compileBtn.parentNode.insertBefore(aiChatBtn, compileBtn);
    } else {
        headerDiv.appendChild(aiChatBtn);
    }
}

