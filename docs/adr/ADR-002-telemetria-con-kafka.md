# ADR-002: telemetría con Kafka

Estado: aceptado.

## Contexto

Cada dron en vuelo emite un dato por segundo. Lo quiere el mapa en el momento y
puede quererlo cualquier análisis posterior. En Postgres serían escrituras
constantes compitiendo con las transacciones de entregas y drones.

## Decisión

El simulador publica en `telemetry.events`, con el `delivery_id` como clave, y
guarda el último punto en Redis (`drone:{id}:pos`, TTL 10 s). `api` lee el topic
desde el final, sin consumer group, y reparte por WebSocket. `reports` lo lee
con su propio grupo.

La telemetría es informativa: no cambia el estado de la entrega. Ese lo escribe
el simulador directo en Postgres al terminar el vuelo.

## Consecuencias

Sumar un lector no toca al simulador. El mapa puede perder muestras (un cliente
lento, un reinicio): la siguiente llega en un segundo. Al leer desde el final y
con una sola partición, escalar a varias particiones pediría repartirlas entre
lectores. `deliveries_report` no guarda trayectorias, así que hoy `reports` solo
cuenta las muestras.
