package generator

import "bytes"

// RenderTemplate renders the template with the provided data
func RenderTemplate(tmpl string, data interface{}) (string, error) {
	var buf bytes.Buffer
	// In a real implementation, this would use Go's html/template package
	// For now, this is a placeholder function
	return buf.String(), nil
}

// MergeCSS merges multiple CSS files or strings into a single CSS string
func MergeCSS(cssParts ...string) string {
	var result string
	for _, css := range cssParts {
		result += css
	}
	return result
}

// MergeJS merges multiple JavaScript files or strings into a single JS string
func MergeJS(jsParts ...string) string {
	var result string
	for _, js := range jsParts {
		result += js
	}
	return result
}