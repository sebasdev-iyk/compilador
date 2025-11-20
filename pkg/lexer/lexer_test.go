package lexer

import (
	"testing"
)

func TestLexerInitialization(t *testing.T) {
	input := "tienda { config { nombre = \"Test\" } }"
	lexer := NewLexer(input)

	if lexer == nil {
		t.Error("Expected lexer to be initialized, got nil")
	}

	if lexer.Input != input {
		t.Errorf("Expected Input to be '%s', got '%s'", input, lexer.Input)
	}

	if lexer.Posicion != 0 {
		t.Errorf("Expected Posicion to be 0, got %d", lexer.Posicion)
	}
}

func TestLexerTokens(t *testing.T) {
	input := "tienda { config { nombre = \"Test Store\" } }"
	lexer := NewLexer(input)

	// Test first token
	token, lexema := lexer.ObtenerToken()
	if token != TIENDA {
		t.Errorf("Expected first token to be TIENDA (%d), got %d", TIENDA, token)
	}
	if lexema != "tienda" {
		t.Errorf("Expected first lexema to be 'tienda', got '%s'", lexema)
	}

	// Test second token
	token, lexema = lexer.ObtenerToken()
	if token != ALLAVE {
		t.Errorf("Expected second token to be ALLAVE (%d), got %d", ALLAVE, token)
	}
	if lexema != "{" {
		t.Errorf("Expected second lexema to be '{', got '%s'", lexema)
	}
}

func TestLexerWithNumbers(t *testing.T) {
	input := "precio = 299.99"
	lexer := NewLexer(input)

	// Skip 'precio' token
	lexer.ObtenerToken()
	// Skip '=' token
	lexer.ObtenerToken()
	// Get the number token
	token, lexema := lexer.ObtenerToken()

	if token != NUMERO {
		t.Errorf("Expected number token to be NUMERO (%d), got %d", NUMERO, token)
	}
	if lexema != "299.99" {
		t.Errorf("Expected number lexema to be '299.99', got '%s'", lexema)
	}
}

func TestLexerWithStrings(t *testing.T) {
	input := "nombre = \"Test Store\""
	lexer := NewLexer(input)

	// Skip 'nombre' token
	lexer.ObtenerToken()
	// Skip '=' token
	lexer.ObtenerToken()
	// Get the string token
	token, lexema := lexer.ObtenerToken()

	if token != CADENA {
		t.Errorf("Expected string token to be CADENA (%d), got %d", CADENA, token)
	}
	if lexema != "Test Store" {
		t.Errorf("Expected string lexema to be 'Test Store', got '%s'", lexema)
	}
}