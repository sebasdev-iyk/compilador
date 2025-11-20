package generator

import (
	"strings"
	"testing"
)

func TestCSSStylesContainsRequiredSelectors(t *testing.T) {
	if !strings.Contains(CSSStyles, ".header") {
		t.Error("Expected CSS to contain .header selector")
	}

	if !strings.Contains(CSSStyles, ".producto") {
		t.Error("Expected CSS to contain .producto selector")
	}

	if !strings.Contains(CSSStyles, ".btn-agregar-carrito") {
		t.Error("Expected CSS to contain .btn-agregar-carrito selector")
	}
}

func TestCSSStylesContainsResponsiveDesign(t *testing.T) {
	if !strings.Contains(CSSStyles, "@media (max-width: 768px)") {
		t.Error("Expected CSS to contain responsive design media query")
	}
}

func TestCSSStylesContainsCategoryFilterStyles(t *testing.T) {
	if !strings.Contains(CSSStyles, ".category-btn") {
		t.Error("Expected CSS to contain category button styles")
	}
}

func TestCSSStylesContainsModalStyles(t *testing.T) {
	if !strings.Contains(CSSStyles, ".modal") {
		t.Error("Expected CSS to contain modal styles")
	}
	
	if !strings.Contains(CSSStyles, ".modal-content") {
		t.Error("Expected CSS to contain modal content styles")
	}
}