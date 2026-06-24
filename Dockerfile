# --- Etapa 1: Compilacion (Builder) ---
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copiar archivos de dependencias
COPY go.mod go.sum ./
RUN go mod download

# Copiar el codigo fuente y compilar el binario nativo
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o educonnect-api main.go

# --- Etapa 2: Produccion (Imagen Final) ---
FROM alpine:3.19

WORKDIR /app

# Copiar solo el binario compilado desde la etapa anterior
COPY --from=builder /app/educonnect-api .

# Crear un usuario sin privilegios por seguridad
RUN adduser -D appuser
USER appuser

EXPOSE 8080

# Ejecutar el binario directamente
CMD ["./educonnect-api"]
