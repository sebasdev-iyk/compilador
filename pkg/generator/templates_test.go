package generator

import (
	"strings"
	"testing"
)

func TestHTMLTemplateStructure(t *testing.T) {
	if !strings.Contains(HTMLTemplate, "{{.Config.Nombre}}") {
		t.Error("Expected HTML template to contain store name placeholder")
	}

	if !strings.Contains(HTMLTemplate, "{{.Config.Idioma}}") {
		t.Error("Expected HTML template to contain language placeholder")
	}

	if !strings.Contains(HTMLTemplate, "{{range .Productos}}") {
		t.Error("Expected HTML template to contain products range")
	}
}

func TestGetTemplate(t *testing.T) {
	tmpl, err := GetTemplate()
	if err != nil {
		t.Errorf("Expected no error when getting template, got %v", err)
	}

	if tmpl == nil {
		t.Error("Expected template to not be nil")
	}
}

func TestTemplateContainsCSSPlaceholder(t *testing.T) {
	if !strings.Contains(HTMLTemplate, "{{.CSS}}") {
		t.Error("Expected HTML template to contain CSS placeholder")
	}
}

func TestTemplateContainsJSPlaceholder(t *testing.T) {
	if !strings.Contains(HTMLTemplate, "{{.JS}}") {
		t.Error("Expected HTML template to contain JS placeholder")
	}
}