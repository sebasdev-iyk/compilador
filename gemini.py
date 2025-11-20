import google.generativeai as genai

# Configura tu API key (RECOMENDADO: usa variable de entorno en producción)
API_KEY = "AIzaSyD9GGsr8UgltC81I8xCRlPxgQv6YE9Aqas"  # Usa tu API key real
genai.configure(api_key=API_KEY)

# Selecciona un modelo disponible (gemini-2.5-flash es rápido y eficiente)
model = genai.GenerativeModel('gemini-2.5-flash')

# Genera contenido con un solo mensaje
response = model.generate_content("Hola, ¿puedes saludarme?")
print(response.text)
