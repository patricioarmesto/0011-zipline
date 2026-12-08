#!/bin/sh
# Corre los tests de Postgres en una base descartable (zipline_test) dentro de la
# red del compose, sin publicar puertos ni tocar los datos de la demo.
set -e
cd "$(dirname "$0")/.."
docker compose up -d --wait postgres
psql() { docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -q -U zipline "$@"; }
psql -d zipline -c 'DROP DATABASE IF EXISTS zipline_test' -c 'CREATE DATABASE zipline_test'
psql -d zipline_test < db/postgres/init.sql
docker run --rm --network "$(basename "$PWD")_default" -v "$PWD":/src -w /src \
  -v zipline-gomod:/go/pkg/mod -v zipline-gocache:/root/.cache/go-build \
  -e TEST_POSTGRES_DSN='postgres://zipline:zipline@postgres:5432/zipline_test?sslmode=disable' \
  golang:1.26-alpine go test -count=1 -v ./internal/store
