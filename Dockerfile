# ETAPA 1: Construcción
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copia los archivos de go.mod y go.sum para descargar las dependencias
COPY go.mod go.sum ./
RUN go mod download

# Copia el código fuente
COPY . .

# Construye la aplicación. -o /app/binario asegura que el binario se llame 'binario'
# -ldflags -s -w reduce el tamaño del binario final
RUN go build -ldflags "-s -w" -o /app/binario ./cmd/api

# ETAPA 2: Final (Binario de ejecución)
# Usamos una imagen base muy pequeña para producción (menor superficie de ataque)
FROM alpine:latest

# Crea un usuario no root para seguridad (buena práctica)
RUN adduser -D appuser
USER appuser

WORKDIR /app

# Copia el binario desde la etapa de construcción
COPY --from=builder /app/binario .

# Copia la clave pública necesaria para la autenticación
COPY docker/public.pem ./docker/public.pem

# Define el puerto de la aplicación
EXPOSE 8080

# Comando de ejecución
CMD ["/app/binario"]