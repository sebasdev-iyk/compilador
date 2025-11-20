package generator

import (
	"bytes"
	"compiladordeep/regresar/internal/types"
	"html/template"
	"sync"
)

// Generator generates HTML from store data
type Generator struct {
	mutex sync.RWMutex
}

var defaultGenerator = NewGenerator()

// NewGenerator creates a new Generator instance
func NewGenerator() *Generator {
	return &Generator{}
}

// GenerateHTML generates HTML from store data
func (g *Generator) GenerateHTML(tienda types.Tienda) (string, error) {
	g.mutex.RLock()
	defer g.mutex.RUnlock()

	// Get the basic template
	tmpl, err := GetTemplate()
	if err != nil {
		return "", err
	}

	// Create the context using the proper template data structure
	context := HTMLTemplateData{
		Tienda: tienda,
		CSS:    template.CSS(CSSStyles),
		JS:     template.JS(JSScripts),
	}

	var htmlBuffer bytes.Buffer
	err = tmpl.Execute(&htmlBuffer, context)
	if err != nil {
		return "", err
	}

	return htmlBuffer.String(), nil
}

// GenerateHTML generates HTML from store data using the default generator
func GenerateHTML(tienda types.Tienda) (string, error) {
	return defaultGenerator.GenerateHTML(tienda)
}

// GenerateCartHTML generates HTML for the shopping cart page
func (g *Generator) GenerateCartHTML(tienda types.Tienda) (string, error) {
	g.mutex.RLock()
	defer g.mutex.RUnlock()

	// Get the cart template
	tmpl, err := GetCartTemplate()
	if err != nil {
		return "", err
	}

	// Create the context using the proper template data structure
	context := HTMLTemplateData{
		Tienda: tienda,
		CSS:    template.CSS(CSSStyles),
		JS:     template.JS(JSScripts),
	}

	var htmlBuffer bytes.Buffer
	err = tmpl.Execute(&htmlBuffer, context)
	if err != nil {
		return "", err
	}

	return htmlBuffer.String(), nil
}

// GenerateCartHTML generates HTML for the shopping cart page using the default generator
func GenerateCartHTML(tienda types.Tienda) (string, error) {
	return defaultGenerator.GenerateCartHTML(tienda)
}

// GenerateCheckoutHTML generates HTML for the checkout page
func (g *Generator) GenerateCheckoutHTML(tienda types.Tienda) (string, error) {
	g.mutex.RLock()
	defer g.mutex.RUnlock()

	// Get the checkout template
	tmpl, err := GetCheckoutTemplate()
	if err != nil {
		return "", err
	}

	// Create the context using the proper template data structure
	context := HTMLTemplateData{
		Tienda: tienda,
		CSS:    template.CSS(CSSStyles),
		JS:     template.JS(JSScripts),
	}

	var htmlBuffer bytes.Buffer
	err = tmpl.Execute(&htmlBuffer, context)
	if err != nil {
		return "", err
	}

	return htmlBuffer.String(), nil
}

// GenerateCheckoutHTML generates HTML for the checkout page using the default generator
func GenerateCheckoutHTML(tienda types.Tienda) (string, error) {
	return defaultGenerator.GenerateCheckoutHTML(tienda)
}
