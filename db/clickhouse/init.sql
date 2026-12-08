-- Copia para reportes: se puede borrar sin perder ninguna entrega, porque la
-- verdad está en Postgres. Hay una fila por cada cambio de estado.
-- La zona horaria en la columna hace que toDate() corte el día en Buenos Aires.
-- Particionar por mes permite descartar historia vieja de a bloques.
CREATE TABLE IF NOT EXISTS zipline.deliveries_report
(
    date         DateTime('America/Argentina/Buenos_Aires'),
    delivery_id  UUID,
    hub_id       String,
    status       String,
    weight_kg    Float64,
    duration_sec UInt32
)
ENGINE = MergeTree()
PARTITION BY toYYYYMM(date)
ORDER BY (date, status);
