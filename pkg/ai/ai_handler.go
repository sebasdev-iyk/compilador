package ai

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"os/exec"
	"strings"
)

// AIRequest representa la solicitud al asistente de IA
type AIRequest struct {
	Message string `json:"message"`
	Code    string `json:"code"`
}

// AIResponse representa la respuesta del asistente de IA
type AIResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Error   string `json:"error,omitempty"`
}

// GenerateContent comunica con el script de Python para generar contenido con IA
func GenerateContent(message, code string) (string, error) {
	// Crear un script temporal para enviar la solicitud
	script := fmt.Sprintf(`
import google.generativeai as genai
import sys
import json

# Configura tu API key (RECOMENDADO: usa variable de entorno en producción)
API_KEY = "AIzaSyD9GGsr8UgltC81I8xCRlPxgQv6YE9Aqas"  # Usa tu API key real
genai.configure(api_key=API_KEY)

# Selecciona un modelo disponible (gemini-2.5-flash es rápido y eficiente)
model = genai.GenerativeModel('gemini-2.5-flash')

# Recibe el mensaje del usuario y el código actual
user_message = sys.argv[1] if len(sys.argv) > 1 else ""
code_context = sys.argv[2] if len(sys.argv) > 2 else ""

# Prepara el prompt con el contexto del código
prompt = f"Eres un asistente de programación especializado en StoreScript, un lenguaje de dominio específico para crear tiendas en línea. El usuario está editando un archivo StoreScript. El código actual es:\\n\\n{code_context}\\n\\nEl usuario pregunta: {user_message}\\n\\nResponde de forma clara y concisa, proporcionando sugerencias de código o explicaciones relevantes para el contexto de StoreScript."

try:
    response = model.generate_content(prompt)
    print(response.text)
except Exception as e:
    print(f"Error: {str(e)}")
`)

	// Escribir el script a un archivo temporal
	scriptFile := "/tmp/gemini_request.py"
	err := writeToFile(scriptFile, script)
	if err != nil {
		return "", err
	}

	// Preparar los argumentos para el script Python
	args := []string{scriptFile, message, code}

	// Ejecutar el script Python
	cmd := exec.Command("python3", args...)
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err = cmd.Run()
	if err != nil {
		return "", fmt.Errorf("error ejecutando script Python: %v, stderr: %s", err, stderr.String())
	}

	response := strings.TrimSpace(out.String())
	if strings.HasPrefix(response, "Error:") {
		return "", fmt.Errorf(response)
	}

	return response, nil
}

// writeToFile escribe contenido a un archivo
func writeToFile(filename, content string) error {
	return ioutil.WriteFile(filename, []byte(content), 0644)
}