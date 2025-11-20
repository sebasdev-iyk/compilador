package types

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

// Estructuras de datos para la tienda
type Config struct {
	Nombre  string
	Moneda  string
	Idioma  string
}

type Colores struct {
	Primario   string
	Secundario string
	Fondo      string
	Texto      string
	Titulos    string
}

type Tipografia struct {
	Titulos string
	Cuerpo  string
}

type Layout struct {
	Estructura string
	Botones    string
	Alineacion string
}

type Tema struct {
	Colores     Colores
	Tipografia  Tipografia
	Layout      Layout
}

type Categoria struct {
	ID          string
	Nombre      string
	Descripcion string
	SeoTitulo   string
	SeoTags     []string
}

type Producto struct {
	ID          string
	Nombre      string
	Descripcion string
	Categoria   string
	Imagen      string
	Precio      float64
	Stock       int
	SeoTitulo   string
	SeoTags     []string
}

type Tienda struct {
	Config     Config
	Tema       Tema
	Categorias map[string]Categoria
	Productos  map[string]Producto
}

type Atributos struct {
	Lexema string
	Token  int
	Tipo   string
	Valor  string
	Estado string
}

// Estructura para manejar la tienda compilada de forma segura
type StoreManager struct {
	Tienda Tienda
	Valida bool
}