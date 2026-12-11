# Etapa 1: compilar. Cuando exista web/, se agrega antes una etapa con Node que construye el frontend.
FROM golang:1.26-alpine AS build
WORKDIR /src

# Copiar primero solo go.mod/go.sum: esta capa queda en caché mientras no cambien las dependencias.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# Etapa 2: imagen final mínima (sin shell ni gestor de paquetes), corre como usuario no root.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/server /server
EXPOSE 8080
ENTRYPOINT ["/server"]
