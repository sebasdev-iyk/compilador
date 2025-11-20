# Compilador de Tiendas Online

## Descripción del Proyecto

Este proyecto es un compilador de tiendas online que permite definir la estructura, productos y configuración de una tienda mediante un lenguaje específico de dominio (DSL). El sistema convierte este código en una tienda web funcional con interfaz visual, permitiendo a los usuarios crear tiendas personalizadas de manera sencilla y programática.

## Arquitectura del Proyecto

El proyecto sigue una arquitectura modular dividida en varios componentes:

### Directorios Principales

- `main.go`: Punto de entrada del servidor web que gestiona las rutas HTTP y coordina los diferentes componentes del sistema.
- `internal/`: Contiene tipos de datos compartidos entre paquetes del sistema.
  - `types/`: Define estructuras de datos comunes como `Tienda`, `Producto`, `Config`, etc.
- `pkg/`: Contiene los paquetes principales del compilador:
  - `generator/`: Responsable de generar el HTML final de la tienda a partir de los datos estructurados.
  - `lexer/`: Analizador léxico que convierte el código fuente en tokens.
  - `parser/`: Analizador sintáctico que interpreta los tokens y construye la estructura de datos de la tienda.
  - `store/`: Gestiona el almacenamiento y recuperación de los datos de la tienda de manera segura en entornos concurrentes.
- `static/`: Contiene los recursos estáticos del editor web:
  - `script.js`: Lógica del cliente para la compilación en tiempo real y persistencia local.
  - `style.css`: Estilos CSS para el editor web.
- `templates/`: Contiene las plantillas HTML del servidor:
  - `index.html`: Interfaz del editor web donde los usuarios escriben el código de la tienda.
- `tienda.html`: Plantilla de ejemplo que demuestra la generación de una tienda básica.

### Componentes del Sistema

1. **Servidor Web (`main.go`)**:
   - Inicia un servidor HTTP en el puerto 8030 (anteriormente puerto 8080)
   - Proporciona rutas para:
     - `/`: Editor web para escribir código DSL
     - `/compile`: Endpoint para compilar y previsualizar la tienda
     - `/store`: Vista pública de la tienda generada
     - `/cart`: Página de carrito de compras
   - Sirve archivos estáticos desde el directorio `static/`

2. **Lexer (`pkg/lexer`)**:
   - Analiza el código fuente y lo convierte en tokens
   - Reconoce palabras clave del lenguaje como `tienda`, `config`, `producto`, `categoria`, etc.
   - Detecta valores como cadenas, números, colores hexadecimales y identificadores

3. **Parser (`pkg/parser`)**:
   - Toma los tokens del lexer y construye una representación estructurada de la tienda
   - Valida la sintaxis del código DSL
   - Genera una estructura de datos que representa la tienda completa

4. **Generator (`pkg/generator`)**:
   - Convierte la estructura de datos de la tienda en HTML/CSS funcional
   - Utiliza plantillas HTML para generar la interfaz de usuario
   - Aplica configuraciones de tema como colores, tipografía y layout
   - Arquitectura modularizada en los siguientes módulos:
     - `generator.go`: Lógica principal del generador y funcionalidad de generación HTML
     - `templates.go`: Plantillas HTML y estructura de plantillas
     - `styles.go`: Funcionalidad de estilos CSS
     - `scripts.go`: Funcionalidad de JavaScript
     - `helpers.go`: Funciones auxiliares para la generación

5. **Store (`pkg/store`)**:
   - Gestiona el estado de la tienda de manera thread-safe
   - Proporciona métodos para almacenar y recuperar los datos de la tienda
   - Mantiene una instancia global de la tienda actual

6. **Interfaz Web (`static/`, `templates/`)**:
   - Editor con persistencia local usando `localStorage`
   - Previsualización en tiempo real de la tienda generada
   - Interfaz basada en IBM Carbon Design System

## Funcionalidades

- Definición de tiendas mediante un lenguaje específico de dominio
- Configuración de productos, categorías y temas visuales
- Previsualización en tiempo real de la tienda generada
- Compilación de código DSL a HTML/CSS funcional
- Servidor web integrado para edición y visualización
- Página de carrito de compras con productos de ejemplo
- Sistema de autenticación con opciones para iniciar sesión o registrarse
- Navegación fluida entre páginas (inicio, tienda, carrito)