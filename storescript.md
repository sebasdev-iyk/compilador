# StoreScript Language Tutorial

StoreScript is a domain-specific language (DSL) designed for defining online stores programmatically. This tutorial will guide you through the syntax and features of StoreScript.

## Basic Structure

A StoreScript file consists of a main `tienda` block that contains configurations, categories, and products:

```
tienda {
    config {
        // Store configuration
    }
    
    tema {
        // Visual theme settings
    }
    
    categoria "category_id" {
        // Category definition
    }
    
    producto "product_id" {
        // Product definition
    }
}
```

## Store Configuration

The `config` block is where you define the basic settings for your store:

```
tienda {
    config {
        nombre = "My Awesome Store"
        seo_titulo = "Welcome to My Store"
        seo_tags = "online, shopping, ecommerce"
        moneda = USD
        idioma = es
    }
}
```

### Configuration Properties:
- `nombre` - Store name
- `seo_titulo` - SEO title for the store
- `seo_tags` - SEO keywords
- Supported currencies: USD, EUR, PEN
- Supported languages: es (Spanish)

## Theme Configuration

The `tema` block controls the visual appearance of your store:

```
tienda {
    config {
        nombre = "My Store"
        moneda = USD
        idioma = es
    }
    
    tema {
        colores {
            primario = #3498db
            secundario = #2ecc71
            fondo = #ffffff
            texto = #000000
            titulos = #2c3e50
            cuerpo = #7f8c8d
        }
        
        tipografia = sans_serif
        layout = grid_tres
        botones = redondeado
        alineacion = centro
    }
}
```

### Theme Options:
- Colors:
  - `primario` - Primary color
  - `secundario` - Secondary color
  - `fondo` - Background color
  - `texto` - Text color
  - `titulos` - Title color
  - `cuerpo` - Body text color
- Typography: `serif`, `sans_serif`
- Layout: `grid_dos`, `grid_tres`, `grid_cuatro`
- Button style: `redondeado` (rounded), `cuadrado` (square)
- Alignment: `izquierda` (left), `centro` (center), `derecha` (right)

## Categories

Categories group related products together:

```
categoria "electronics" {
    nombre = "Electronics"
    descripcion = "All electronic gadgets and accessories"
}

categoria "clothing" {
    nombre = "Clothing"
    descripcion = "Fashion and apparel"
}
```

## Products

Product definitions include all the necessary information to list an item in your store:

```
producto "laptop123" {
    nombre = "Gaming Laptop"
    descripcion = "High-performance laptop for gaming"
    imagen = "laptop.jpg"
    precio = 1299.99
    stock = 10
    categoria = "electronics"
}

producto "tshirt456" {
    nombre = "Cotton T-Shirt"
    descripcion = "Comfortable cotton t-shirt"
    imagen = "tshirt.jpg"
    precio = 19.99
    stock = 50
    categoria = "clothing"
}
```

### Product Properties:
- `nombre` - Product name
- `descripcion` - Product description
- `imagen` - Image file name
- `precio` - Price (number)
- `stock` - Available quantity (integer)
- `categoria` - Category identifier

## Complete Example

Here's a complete StoreScript example that demonstrates all the concepts:

```
tienda {
    config {
        nombre = "Tech Gadgets Store"
        seo_titulo = "Best Tech Gadgets Online"
        seo_tags = "technology, gadgets, electronics"
        moneda = USD
        idioma = es
    }
    
    tema {
        colores {
            primario = #007bff
            secundario = #28a745
            fondo = #f8f9fa
            texto = #212529
            titulos = #1a1a1a
            cuerpo = #6c757d
        }
        
        tipografia = sans_serif
        layout = grid_tres
        botones = redondeado
        alineacion = centro
    }
    
    categoria "phones" {
        nombre = "Smartphones"
        descripcion = "Latest smartphone models"
    }
    
    categoria "laptops" {
        nombre = "Laptops"
        descripcion = "Powerful laptops for work and play"
    }
    
    producto "iphone13" {
        nombre = "iPhone 13"
        descripcion = "The latest iPhone with advanced features"
        imagen = "iphone13.jpg"
        precio = 699.00
        stock = 25
        categoria = "phones"
    }
    
    producto "macbook" {
        nombre = "MacBook Pro"
        descripcion = "Professional laptop with high performance"
        imagen = "macbook.jpg"
        precio = 1299.00
        stock = 15
        categoria = "laptops"
    }
}
```

## Comments

StoreScript supports single-line comments using `//`:

```
tienda {
    config {
        nombre = "My Store" // This is the store name
        moneda = USD       // USD is the currency
        idioma = es        // Spanish language
    }
}
```

## Syntax Rules

1. Identifiers (like category and product IDs) must start with a letter or underscore
2. String values are enclosed in double quotes
3. Numeric values are numbers (integers or decimals)
4. Hexadecimal colors start with a `#` symbol
5. Property names and keywords are lowercase
6. Blocks are enclosed in curly braces `{` and `}`
7. Properties are assigned using the equals sign `=`

## Special Features

### Emoji Support
The language includes a special smiley token `:)` that can be used in expressions.

### Value Types
- Strings: `"text value"`
- Numbers: `123` or `123.45`
- Colors: `#ff0000`
- Identifiers: `product_id`, `_variable`

This tutorial covers the fundamentals of the StoreScript language. With these building blocks, you can create comprehensive online stores with custom configurations, categories, products, and visual themes.