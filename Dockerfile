# Una sola imagen con los cuatro binarios; cada servicio elige el suyo en el
# compose. Compila una vez y todos quedan en la misma versión.
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -o /out/ ./cmd/...

FROM alpine:3.20
COPY --from=build /out/ /usr/local/bin/
USER nobody
CMD ["api"]
