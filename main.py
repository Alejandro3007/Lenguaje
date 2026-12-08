from fastapi import FastAPI

# Crear la aplicación
api = FastAPI(
    title="API de estudiantes",
    description="Sistema de notas UJAP",
    version="1.0.0"
)

# Tu primer endpoint
@api.get("/")
def bienvenida():
    return {
        "mensaje": "API funcionando",
        "version": "1.0.0"
    }
