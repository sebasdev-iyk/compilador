package lexer

import (
	"bufio"
	"compiladordeep/regresar/internal/types"
	"fmt"
	"os"
	"strings"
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
	FIN = 666
	ERROR = 999
)

type Lexer struct {
	Input        string
	Posicion     int
	LineNumber   int
	TablaSimbolos map[string]types.Atributos
}

func NewLexer(input string) *Lexer {
	l := &Lexer{
		Input:        input,
		Posicion:     0,
		LineNumber:   1,
		TablaSimbolos: make(map[string]types.Atributos),
	}

	l.inicializarTablaSimbolos()
	return l
}

func (l *Lexer) inicializarTablaSimbolos() {
	palabrasClave := map[string]int{
		"tienda": TIENDA, "config": CONFIG, "tema": TEMA, "categoria": CATEGORIA, "producto": PRODUCTO,
		"nombre": NOMBRE, "descripcion": DESCRIPCION, "seo_titulo": SEO_TITULO, "seo_tags": SEO_TAGS,
		"imagen": IMAGEN, "precio": PRECIO, "stock": STOCK, "moneda": MONEDA, "idioma": IDIOMA,
		"colores": COLORES, "tipografia": TIPOGRAFIA, "layout": LAYOUT, "primario": PRIMARIO,
		"secundario": SECUNDARIO, "fondo": FONDO, "texto": TEXTO, "titulos": TITULOS, "cuerpo": CUERPO,
		"estructura": ESTRUCTURA, "botones": BOTONES, "alineacion": ALINEACION,
		"USD": IDMONEDA, "EUR": IDMONEDA, "PEN": IDMONEDA, "es": IDIDIOMA,
		"serif": TIPODEFUENTE, "sans_serif": TIPODEFUENTE,
		"grid_dos": VALESTRUCTURA, "grid_tres": VALESTRUCTURA, "grid_cuatro": VALESTRUCTURA,
		"redondeado": VALESTILOBOTONES, "cuadrado": VALESTILOBOTONES,
		"izquierda": VALALINEACION, "centro": VALALINEACION, "derecha": VALALINEACION,
	}

	simbolos := map[string]int{
		"{": ALLAVE, "}": CLLAVE, "=": IGUAL, ":)": DOSPUNTOS, "[": CORCHETE_IZQ,
		"]": CORCHETE_DER, ",": COMA, "#": NUMERAL,
	}

	for palabra, token := range palabrasClave {
		l.TablaSimbolos[palabra] = types.Atributos{
			Lexema: palabra,
			Token:  token,
			Tipo:   "pclave",
			Valor:  "-",
			Estado: "-",
		}
	}

	for simbolo, token := range simbolos {
		l.TablaSimbolos[simbolo] = types.Atributos{
			Lexema: simbolo,
			Token:  token,
			Tipo:   "pclave",
			Valor:  "-",
			Estado: "-",
		}
	}
}

func (l *Lexer) skipEspacios() {
	for l.Posicion < len(l.Input) && (l.Input[l.Posicion] == ' ' || l.Input[l.Posicion] == '\n' || l.Input[l.Posicion] == '\t' || l.Input[l.Posicion] == '\r') {
		if l.Input[l.Posicion] == '\n' {
			l.LineNumber++
		}
		l.Posicion++
	}
}

func (l *Lexer) ObtenerToken() (int, string) {
	l.skipEspacios()

	if l.Posicion >= len(l.Input) {
		return FIN, ""
	}

	// Comentarios
	if l.Posicion+1 < len(l.Input) && l.Input[l.Posicion:l.Posicion+2] == "//" {
		for l.Posicion < len(l.Input) && l.Input[l.Posicion] != '\n' {
			l.Posicion++
		}
		return l.ObtenerToken()
	}

	// Símbolo ":)"
	if l.Posicion+1 < len(l.Input) && l.Input[l.Posicion:l.Posicion+2] == ":)" {
		l.Posicion += 2
		return DOSPUNTOS, ":)"
	}

	// Identificadores y palabras clave
	if l.Posicion < len(l.Input) && (isAlpha(l.Input[l.Posicion]) || l.Input[l.Posicion] == '_') {
		start := l.Posicion
		for l.Posicion < len(l.Input) && isValidIDChar(l.Input[l.Posicion]) {
			l.Posicion++
		}
		lexema := l.Input[start:l.Posicion]

		if attr, exists := l.TablaSimbolos[lexema]; exists && attr.Tipo == "pclave" {
			return attr.Token, lexema
		}

		// Si no es palabra clave, es un ID
		if _, exists := l.TablaSimbolos[lexema]; !exists {
			l.TablaSimbolos[lexema] = types.Atributos{
				Lexema: lexema,
				Token:  ID,
				Tipo:   "identificador",
				Valor:  "NULL",
				Estado: "NULL",
			}
		}
		return ID, lexema
	}

	// Números
	if l.Posicion < len(l.Input) && (isDigit(l.Input[l.Posicion]) || (l.Input[l.Posicion] == '.' && l.Posicion+1 < len(l.Input) && isDigit(l.Input[l.Posicion+1]))) {
		start := l.Posicion
		hasDot := false
		for l.Posicion < len(l.Input) && (isDigit(l.Input[l.Posicion]) || (l.Input[l.Posicion] == '.' && !hasDot)) {
			if l.Input[l.Posicion] == '.' {
				hasDot = true
			}
			l.Posicion++
		}
		return NUMERO, l.Input[start:l.Posicion]
	}

	// Colores hexadecimales
	if l.Posicion < len(l.Input) && l.Input[l.Posicion] == '#' {
		start := l.Posicion
		l.Posicion++
		for l.Posicion < len(l.Input) && isHexChar(l.Input[l.Posicion]) && (l.Posicion-start) < 7 {
			l.Posicion++
		}
		return COLOR_HEX, l.Input[start:l.Posicion]
	}

	// Cadenas entre comillas
	if l.Posicion < len(l.Input) && l.Input[l.Posicion] == '"' {
		l.Posicion++
		start := l.Posicion
		for l.Posicion < len(l.Input) && l.Input[l.Posicion] != '"' {
			l.Posicion++
		}
		lexema := l.Input[start:l.Posicion]
		if l.Posicion < len(l.Input) && l.Input[l.Posicion] == '"' {
			l.Posicion++
		}
		return CADENA, lexema
	}

	// Símbolos individuales
	char := string(l.Input[l.Posicion])
	if attr, exists := l.TablaSimbolos[char]; exists {
		l.Posicion++
		return attr.Token, char
	}

	// Caracter no reconocido
	if l.Posicion < len(l.Input) {
		// Si no es un espacio en blanco, es un error
		if l.Input[l.Posicion] != ' ' && l.Input[l.Posicion] != '\t' && l.Input[l.Posicion] != '\n' && l.Input[l.Posicion] != '\r' {
			errChar := l.Input[l.Posicion]
			lineNumber := l.LineNumber
			l.Posicion++
			// Crear un mensaje de error más descriptivo
			errMsg := fmt.Sprintf("Error léxico en la línea %d: Carácter no reconocido: '%c' (0x%02x)", 
				lineNumber, errChar, errChar)
			// Imprimir el error en la consola
			fmt.Println(errMsg)
			return ERROR, errMsg
		}
	}
	l.Posicion++
	return ERROR, ""
}

// Funciones auxiliares
func isAlpha(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func isHexChar(c byte) bool {
	return isDigit(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func isValidIDChar(c byte) bool {
	return isAlpha(c) || isDigit(c) || c == '-' || c == '_'
}

// Análisis léxico
func (l *Lexer) AnalisisLexico() bool {
	fmt.Println("\n=== ANALISIS LEXICO ===")
	l.Posicion = 0
	l.LineNumber = 1  // Reiniciar contador de líneas

	// Simplemente verificamos que podemos recorrer todos los tokens sin error
	tokenCount := 0
	errors := []string{}

	for {
		startPos := l.Posicion
		startLine := l.LineNumber
		token, lexema := l.ObtenerToken()
		
		if token == FIN {
			break
		}
		
		if token == ERROR {
			errMsg := fmt.Sprintf("Error léxico en la línea %d, posición %d: '%s'", 
				startLine, startPos, lexema)
			errors = append(errors, errMsg)
			continue
		}
		
		tokenCount++

		// Mostramos algunos tokens para demostrar el funcionamiento
		if tokenCount <= 10 {
			fmt.Printf("Token: %d, Lexema: '%s' (Línea %d)\n", token, lexema, startLine)
		}
	}

	// Mostrar resumen de errores
	if len(errors) > 0 {
		fmt.Printf("\n=== SE ENCONTRARON %d ERRORES LÉXICOS ===\n", len(errors))
		for i, err := range errors {
			fmt.Printf("%d. %s\n", i+1, err)
		}
		return false
	}

	fmt.Printf("Análisis léxico completado exitosamente. %d tokens procesados.\n", tokenCount)
	return true
}

// Leer archivo .str
func (l *Lexer) LeerArchivo(nombreArchivo string) error {
	file, err := os.Open(nombreArchivo)
	if err != nil {
		return fmt.Errorf("error al abrir archivo: %v", err)
	}
	defer file.Close()

	var contenido strings.Builder
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		contenido.WriteString(scanner.Text())
		contenido.WriteString("\n")
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error al leer archivo: %v", err)
	}

	l.Input = contenido.String()
	fmt.Printf("Archivo '%s' leído exitosamente (%d caracteres)\n", nombreArchivo, len(l.Input))
	return nil
}