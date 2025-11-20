package parser

import (
	"compiladordeep/regresar/internal/types"
	"compiladordeep/regresar/pkg/lexer"
	"fmt"
)

// Tokens para el lenguaje de tiendas
const (
	TIENDA = iota
	CONFIG
	TEMA
	CATEGORIA
	PRODUCTO
	NOMBRE
	DESCRIPCION
	SEO_TITULO
	SEO_TAGS
	IMAGEN
	PRECIO
	STOCK
	MONEDA
	IDIOMA
	COLORES
	TIPOGRAFIA
	LAYOUT
	PRIMARIO
	SECUNDARIO
	FONDO
	TEXTO
	TITULOS
	CUERPO
	ESTRUCTURA
	BOTONES
	ALINEACION
	ALLAVE
	CLLAVE
	IGUAL
	DOSPUNTOS
	CORCHETE_IZQ
	CORCHETE_DER
	COMA
	NUMERAL
	CADENA
	NUMERO
	ID
	COLOR_HEX
	IDMONEDA
	IDIDIOMA
	TIPODEFUENTE
	VALESTRUCTURA
	VALESTILOBOTONES
	VALALINEACION
	FIN   = 666
	ERROR = 999
)

type Parser struct {
	Lexer      *lexer.Lexer
	TiendaData types.Tienda
	Errors     []string
}

func NewParser(input string) *Parser {
	l := lexer.NewLexer(input)
	p := &Parser{
		Lexer: l,
		TiendaData: types.Tienda{
			Categorias: make(map[string]types.Categoria),
			Productos:  make(map[string]types.Producto),
		},
		Errors: []string{},
	}

	return p
}

// Análisis sintáctico simplificado
func (p *Parser) AnalisisSintactico() bool {
	fmt.Println("\n=== ANALISIS SINTACTICO ===")
	p.Lexer.Posicion = 0

	// Simplemente verificamos que podemos recorrer todos los tokens sin error
	tokenCount := 0
	for {
		token, lexema := p.Lexer.ObtenerToken()
		if token == FIN {
			break
		}
		if token == ERROR {
			fmt.Printf("Error sintactico en la posicion: %d\n", p.Lexer.Posicion)
			return false
		}
		tokenCount++

		// Mostramos algunos tokens para demostrar el funcionamiento
		if tokenCount <= 10 {
			fmt.Printf("Token %d: %s\n", token, lexema)
		}
	}

	fmt.Printf("Analisis sintactico completado exitosamente. Tokens procesados: %d\n", tokenCount)
	return true
}

func (p *Parser) addError(message string) {
	p.Errors = append(p.Errors, message)
}

func (p *Parser) GetErrors() []string {
	return p.Errors
}

func (p *Parser) mostrarError(codigo int, info int) {
	var msg string
	switch codigo {
	case 100:
		msg = fmt.Sprintf("Error lexico - Caracter no reconocido (Línea %d)", p.Lexer.LineNumber)
	case 200:
		msg = fmt.Sprintf("Error sintactico - Final inesperado. Estado actual: %d (Línea %d)", info, p.Lexer.LineNumber)
	case 300:
		msg = fmt.Sprintf("Error sintactico - Transicion no permitida. Token: %d (Línea %d)", info, p.Lexer.LineNumber)
	default:
		msg = fmt.Sprintf("Error desconocido (Línea %d)", p.Lexer.LineNumber)
	}
	fmt.Println(msg)
	p.addError(msg)
}

// Análisis semántico y procesamiento de datos de la tienda
func (p *Parser) Parse() bool {
	fmt.Println("\n=== PROCESANDO DATOS DE LA TIENDA ===")

	// Resetear datos antes de procesar
	p.TiendaData = types.Tienda{
		Categorias: make(map[string]types.Categoria),
		Productos:  make(map[string]types.Producto),
	}

	// Volver al inicio para análisis sintáctico completo
	p.Lexer.Posicion = 0

	// Obtener primer token
	token, _ := p.Lexer.ObtenerToken()

	// Esperar la declaración de tienda
	if token != TIENDA {
		p.mostrarError(200, token)
		return false
	}

	// Esperar llave de apertura
	token, _ = p.Lexer.ObtenerToken()
	if token != ALLAVE {
		p.mostrarError(200, token)
		return false
	}

	// Procesar bloques dentro de la tienda
	for {
		var currentToken int
		currentToken, _ = p.Lexer.ObtenerToken()

		if currentToken == CLLAVE { // Cierre de la tienda
			break
		}

		if currentToken == CONFIG {
			p.procesarConfig()
		} else if currentToken == TEMA {
			p.procesarTema()
		} else if currentToken == CATEGORIA {
			p.procesarCategoria()
		} else if currentToken == PRODUCTO {
			p.procesarProducto()
		} else if currentToken == FIN {
			break
		}
	}

	fmt.Printf("Datos procesados: %d categorías, %d productos\n", len(p.TiendaData.Categorias), len(p.TiendaData.Productos))
	if len(p.Errors) > 0 {
		return false
	}
	return true
}

// Procesar bloque config
func (p *Parser) procesarConfig() {
	// Esperar llave de apertura
	token, _ := p.Lexer.ObtenerToken()
	if token != ALLAVE {
		return
	}

	for {
		token, lexema := p.Lexer.ObtenerToken()
		if token == CLLAVE { // Cierre del bloque config
			break
		}

		if token == NOMBRE {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == CADENA || token == ID {
				p.TiendaData.Config.Nombre = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				fmt.Println("Error: Se esperaba :) después de la asignación de nombre")
				continue
			}
		} else if token == MONEDA {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == IDMONEDA {
				p.TiendaData.Config.Moneda = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				fmt.Println("Error: Se esperaba :) después de la asignación de moneda")
				continue
			}
		} else if token == IDIOMA {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == IDIDIOMA {
				p.TiendaData.Config.Idioma = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				fmt.Println("Error: Se esperaba :) después de la asignación de idioma")
				continue
			}
		}
	}
}

// Procesar bloque tema
func (p *Parser) procesarTema() {
	// Esperar llave de apertura
	token, _ := p.Lexer.ObtenerToken()
	if token != ALLAVE {
		return
	}

	for {
		token, _ := p.Lexer.ObtenerToken()
		if token == CLLAVE { // Cierre del bloque tema
			break
		}

		if token == COLORES {
			p.procesarColores()
		} else if token == TIPOGRAFIA {
			p.procesarTipografia()
		} else if token == LAYOUT {
			p.procesarLayout()
		}
	}
}

// Procesar bloque colores
func (p *Parser) procesarColores() {
	// Esperar llave de apertura
	token, _ := p.Lexer.ObtenerToken()
	if token != ALLAVE {
		return
	}

	for {
		token, lexema := p.Lexer.ObtenerToken()
		if token == CLLAVE { // Cierre del bloque colores
			break
		}

		if token == PRIMARIO {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == COLOR_HEX || token == CADENA || token == ID {
				p.TiendaData.Tema.Colores.Primario = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				fmt.Println("Error: Se esperaba :) después de la asignación de color primario")
				continue
			}
		} else if token == SECUNDARIO {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == COLOR_HEX || token == CADENA || token == ID {
				p.TiendaData.Tema.Colores.Secundario = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				fmt.Println("Error: Se esperaba :) después de la asignación de color secundario")
				continue
			}
		} else if token == FONDO {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == COLOR_HEX || token == CADENA || token == ID {
				p.TiendaData.Tema.Colores.Fondo = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				fmt.Println("Error: Se esperaba :) después de la asignación de color fondo")
				continue
			}
		} else if token == TEXTO {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == COLOR_HEX || token == CADENA || token == ID {
				p.TiendaData.Tema.Colores.Texto = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				fmt.Println("Error: Se esperaba :) después de la asignación de color texto")
				continue
			}
		} else if token == TITULOS {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == COLOR_HEX || token == CADENA || token == ID {
				p.TiendaData.Tema.Colores.Titulos = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				fmt.Println("Error: Se esperaba :) después de la asignación de color titulos")
				continue
			}
		}
	}
}

// Procesar bloque tipografia
func (p *Parser) procesarTipografia() {
	// Esperar llave de apertura
	token, _ := p.Lexer.ObtenerToken()
	if token != ALLAVE {
		return
	}

	for {
		token, lexema := p.Lexer.ObtenerToken()
		if token == CLLAVE { // Cierre del bloque tipografia
			break
		}

		if token == TITULOS {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == TIPODEFUENTE || token == CADENA || token == ID {
				p.TiendaData.Tema.Tipografia.Titulos = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				fmt.Println("Error: Se esperaba :) después de la asignación de tipografía titulos")
				continue
			}
		} else if token == CUERPO {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == TIPODEFUENTE || token == CADENA || token == ID {
				p.TiendaData.Tema.Tipografia.Cuerpo = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				fmt.Println("Error: Se esperaba :) después de la asignación de tipografía cuerpo")
				continue
			}
		}
	}
}

// Procesar bloque layout
func (p *Parser) procesarLayout() {
	// Esperar llave de apertura
	token, _ := p.Lexer.ObtenerToken()
	if token != ALLAVE {
		return
	}

	for {
		token, lexema := p.Lexer.ObtenerToken()
		if token == CLLAVE { // Cierre del bloque layout
			break
		}

		if token == ESTRUCTURA {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == VALESTRUCTURA || token == CADENA || token == ID {
				p.TiendaData.Tema.Layout.Estructura = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				fmt.Println("Error: Se esperaba :) después de la asignación de estructura")
				continue
			}
		} else if token == BOTONES {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == VALESTILOBOTONES || token == CADENA || token == ID {
				p.TiendaData.Tema.Layout.Botones = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				fmt.Println("Error: Se esperaba :) después de la asignación de botones")
				continue
			}
		} else if token == ALINEACION {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == VALALINEACION || token == CADENA || token == ID {
				p.TiendaData.Tema.Layout.Alineacion = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				fmt.Println("Error: Se esperaba :) después de la asignación de alineación")
				continue
			}
		}
	}
}

// Procesar bloque categoria
func (p *Parser) procesarCategoria() {
	// Obtener ID de la categoría (entre comillas o ID)
	token, lexema := p.Lexer.ObtenerToken()
	if token != CADENA && token != ID {
		return
	}
	categoriaId := lexema

	// Esperar llave de apertura
	token, _ = p.Lexer.ObtenerToken()
	if token != ALLAVE {
		return
	}

	categoria := types.Categoria{
		ID: categoriaId,
	}

	for {
		token, lexema = p.Lexer.ObtenerToken()
		if token == CLLAVE { // Cierre del bloque categoria
			break
		}

		if token == NOMBRE {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == CADENA || token == ID {
				categoria.Nombre = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				fmt.Println("Error: Se esperaba :) después de la asignación de nombre de categoría")
				continue
			}
		} else if token == DESCRIPCION {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == CADENA || token == ID {
				categoria.Descripcion = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				fmt.Println("Error: Se esperaba :) después de la asignación de descripción de categoría")
				continue
			}
		} else if token == SEO_TITULO {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == CADENA || token == ID {
				categoria.SeoTitulo = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				fmt.Println("Error: Se esperaba :) después de la asignación de seo_titulo de categoría")
				continue
			}
		} else if token == SEO_TAGS {
			// Procesar arreglo de tags
			token, _ = p.Lexer.ObtenerToken() // Esperar corchete izquierdo
			if token != CORCHETE_IZQ {
				continue
			}

			var tags []string
			for {
				token, lexema = p.Lexer.ObtenerToken()
				if token == CORCHETE_DER { // Cierre del arreglo
					break
				}
				if token == CADENA || token == ID {
					tags = append(tags, lexema)
					// Verificar si hay coma
					nextToken, _ := p.Lexer.ObtenerToken()
					if nextToken != COMA {
						p.Lexer.Posicion-- // Retroceder si no es coma
					}
				}
			}
			categoria.SeoTags = tags
			// Esperar :) como terminador después del array
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				p.addError(fmt.Sprintf("Error: Se esperaba :) después del array seo_tags de categoría (Línea %d)", p.Lexer.LineNumber))
				return
			}
		}
	}

	// Agregar la categoría al mapa
	p.TiendaData.Categorias[categoriaId] = categoria
}

// Procesar bloque producto
func (p *Parser) procesarProducto() {
	// Obtener ID del producto (entre comillas o ID)
	token, lexema := p.Lexer.ObtenerToken()
	if token != CADENA && token != ID {
		return
	}
	productoId := lexema

	// Esperar llave de apertura
	token, _ = p.Lexer.ObtenerToken()
	if token != ALLAVE {
		return
	}

	producto := types.Producto{
		ID: productoId,
	}

	for {
		token, lexema = p.Lexer.ObtenerToken()
		if token == CLLAVE { // Cierre del bloque producto
			break
		}

		if token == NOMBRE {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == CADENA || token == ID {
				producto.Nombre = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				p.addError(fmt.Sprintf("Error: Se esperaba :) después de la asignación de nombre de producto (Línea %d)", p.Lexer.LineNumber))
				continue
			}
		} else if token == DESCRIPCION {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == CADENA || token == ID {
				producto.Descripcion = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				p.addError(fmt.Sprintf("Error: Se esperaba :) después de la asignación de descripción de producto (Línea %d)", p.Lexer.LineNumber))
				continue
			}
		} else if token == CATEGORIA {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == CADENA || token == ID {
				producto.Categoria = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				p.addError(fmt.Sprintf("Error: Se esperaba :) después de la asignación de categoría de producto (Línea %d)", p.Lexer.LineNumber))
				continue
			}
		} else if token == IMAGEN {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == CADENA || token == ID {
				producto.Imagen = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				p.addError(fmt.Sprintf("Error: Se esperaba :) después de la asignación de imagen de producto (Línea %d)", p.Lexer.LineNumber))
				continue
			}
		} else if token == PRECIO {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == NUMERO {
				// Convertir lexema a float64
				fmt.Sscanf(lexema, "%f", &producto.Precio)
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				p.addError(fmt.Sprintf("Error: Se esperaba :) después de la asignación de precio de producto (Línea %d)", p.Lexer.LineNumber))
				continue
			}
		} else if token == STOCK {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == NUMERO {
				// Convertir lexema a int
				fmt.Sscanf(lexema, "%d", &producto.Stock)
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				p.addError(fmt.Sprintf("Error: Se esperaba :) después de la asignación de stock de producto (Línea %d)", p.Lexer.LineNumber))
				continue
			}
		} else if token == SEO_TITULO {
			// Esperar el signo igual
			token, _ = p.Lexer.ObtenerToken()
			if token != IGUAL {
				continue
			}
			// Obtener el valor
			token, lexema = p.Lexer.ObtenerToken()
			if token == CADENA || token == ID {
				producto.SeoTitulo = lexema
			}
			// Esperar :) como terminador
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				p.addError(fmt.Sprintf("Error: Se esperaba :) después de la asignación de seo_titulo de producto (Línea %d)", p.Lexer.LineNumber))
				continue
			}
		} else if token == SEO_TAGS {
			// Procesar arreglo de tags
			token, _ = p.Lexer.ObtenerToken() // Esperar corchete izquierdo
			if token != CORCHETE_IZQ {
				continue
			}

			var tags []string
			for {
				token, lexema = p.Lexer.ObtenerToken()
				if token == CORCHETE_DER { // Cierre del arreglo
					break
				}
				if token == CADENA || token == ID {
					tags = append(tags, lexema)
					// Verificar si hay coma
					nextToken, _ := p.Lexer.ObtenerToken()
					if nextToken != COMA {
						p.Lexer.Posicion-- // Retroceder si no es coma
					}
				}
			}
			producto.SeoTags = tags
			// Esperar :) como terminador después del array
			token, _ = p.Lexer.ObtenerToken()
			if token != DOSPUNTOS {
				p.addError(fmt.Sprintf("Error: Se esperaba :) después del array seo_tags de producto (Línea %d)", p.Lexer.LineNumber))
				return
			}
		}
	}

	// Agregar el producto al mapa
	p.TiendaData.Productos[productoId] = producto
}

// GetTienda returns the parsed store data
func (p *Parser) GetTienda() types.Tienda {
	return p.TiendaData
}
