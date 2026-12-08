# Diseño: 0011-zipline — ¿Cómo funciona Zipline?

Curso "¿Cómo funciona...?", nivel Avanzado, fecha 16 mar 2027.

## Intención
Que quien cursa siga una entrega de punta a punta en su máquina y entienda por qué existe cada pieza.
La consigna original (endpoints, tablas, reglas, documentación) vale entera; acá van las decisiones que la completan o la ajustan.

## Metas, no-metas, anti-metas
- Meta: `docker compose up` desde un clon limpio y la demo en http://localhost:3000, repetible sin reiniciar.
- No-metas (fuera de alcance a propósito): vuelo real, control de tráfico aéreo, clima real, optimización de ruta con grafos, Transactional Outbox, DLT, Exactly-Once, Schema Registry, manejo fino de rebalancing, monitoreo de producción.
- Anti-meta: código que funcione pero no se pueda seguir leyendo. También Python, Ollama o Qdrant.

## Restricciones
Go, TypeScript + React + Vite + Tailwind + Leaflet + Recharts, Postgres, Redis, Kafka (KRaft), ClickHouse, Docker Compose.
Misma estructura que 0009 y 0010: `cmd/`, `internal/`, `db/`, `deploy/`, `frontend/`, `scripts/`, `docs/adr/`.
Comentarios didácticos en español rioplatense que expliquen el porqué. Tono profesional, no defensivo.

## Enfoques
1. Un binario, todo en memoria: lo más corto, pero Kafka queda al costado.
2. Un binario comunicado por Kafka: enseña un productor y varios lectores con poco código de infraestructura.
3. **Cuatro servicios (elegido por Patricio):** más parecido a producción, a cambio de más contenedores.

## Servicios
Un módulo Go, un Dockerfile, cuatro binarios. Reemplazan al servicio `backend` de la consigna.

| Servicio | Hace |
|---|---|
| `api` | HTTP de entregas, despacho, posición, WebSocket |
| `assigner` | cada 5 s asigna drones y recarga los disponibles |
| `simulator` | cada 1 s avanza los vuelos |
| `reports` | consume Kafka, escribe en ClickHouse, sirve `/api/stats` |
| `frontend` | nginx: sirve React y reenvía a `api` y `reports`. Único puerto publicado: 3000 |

Más `postgres`, `redis`, `kafka`, `kafka-init` (crea los dos topics, 1 partición) y `clickhouse`.
Los servicios se coordinan por Postgres (estado) y Kafka (eventos); no se llaman entre sí.

## Estados y eventos
`queued → assigned → flying → delivered | failed`. Cada cambio se publica en `deliveries.events`
`{delivery_id, hub_id, drone_id, status, weight_kg, created_at, occurred_at}`, después del commit.
queued y flying los publica `api`; assigned, `assigner`; delivered y failed, `simulator`.

## API
- `GET /health` → 200.
- `GET /hubs`: Hub Norte (`hub-norte`, -34.5600, -58.4600), Hub Centro (`hub-centro`, -34.6037, -58.3816), Hub Sur (`hub-sur`, -34.6600, -58.4300).
- `POST /deliveries` → 201. 400 si `weight_kg` no está en (0, 2], si el hub no existe o las coordenadas no son válidas.
  Un destino fuera de CABA se acepta: así se puede ver actuar al geofencing.
- `GET /deliveries`: las últimas 100.
- `POST /deliveries/{id}/dispatch`: assigned → flying; 404 si no existe, 409 si no está assigned.
- `GET /drones/{id}/position`: lee Redis; 404 si venció.
- `GET /ws?delivery_id=`: `api` lee `telemetry.events` desde el final y reenvía a los clientes de esa entrega.
- `GET /api/stats?by-status`, `?by-day`, `?by-duration`.

## Datos
`deliveries` suma `battery_at_takeoff int` y `took_off_at timestamptz` a las columnas pedidas.
`drones` como en la consigna, 2 por hub (`drone-norte-1`, ...), batería 100, `available`.

## Asignación y recarga
Una transacción por entrega, de la más vieja a la más nueva, con `FOR UPDATE SKIP LOCKED`:
con `hub_id` elegido, solo ese hub; sin él, del más cercano al más lejano. En cada hub, el dron `available` de mayor
batería que tenga al menos max(30, segundos de vuelo). Si no hay, sigue `queued`. La API da 400 si ni con 100% se llega.
Recarga: cada ciclo de 5 s, los `available` suman 10 puntos, tope 100.

## Vuelo
- Velocidad simulada fija: 150 m/s (3 km ≈ 20 s). Con batería 100, más de 15 km no llega.
- El simulador no guarda estado: cada segundo lee las entregas `flying` y calcula posición y batería
  a partir de `took_off_at`. Si se reinicia, los vuelos continúan. No escribe telemetría en Postgres.
- Cada tick: publica `{delivery_id, drone_id, lat, lng, battery, speed}` y hace `SET drone:{id}:pos` con TTL 10 s.
- Orden de chequeo: fuera de CABA (lat -34.705..-34.527, lng -58.531..-58.335) → failed y dron `maintenance`, con log;
  llegó → delivered y dron `available` con la batería restante, considerado de vuelta en su hub;
  batería 0 → failed y dron `maintenance`.
- Un dron en `maintenance` no vuelve. Para restaurar la flota: `docker compose down -v`.

## Reportes
- `deliveries_report(date, delivery_id, hub_id, status, weight_kg, duration_sec)`, MergeTree, como en la consigna.
- Una fila por cambio de estado. `date` = creación de la entrega, en hora de Buenos Aires.
  `duration_sec` = segundos desde la creación hasta ese cambio.
- Las consultas toman el último estado de cada entrega (`argMax` según el orden de estados) y cuentan entregas, no filas.
  Esto ajusta el SQL literal de la consigna, que contaría cada entrega varias veces.
- Tiempo promedio: creación → delivered, solo entregadas.
- Lotes de hasta 500 filas o cada 2 s; el offset se confirma después del insert.
- `telemetry.events` se consume pero no se inserta: la tabla no tiene dónde guardarlo.

## Frontend
Una sola pantalla: formulario y lista a la izquierda, mapa a la derecha, tres gráficos abajo.
El destino se elige con un clic en el mapa; las coordenadas se pueden tipear en una sección plegada (teclado y ejemplos).
La lista muestra estado, dron, batería al despegar y un botón **Despachar** en las `assigned`.
Al elegir una entrega, el mapa dibuja hub → destino y mueve el dron (Redis al abrir, WebSocket después).
La lista se refresca cada 2 s y los gráficos cada 5 s. Leaflet sin envoltorios; los mapas de OpenStreetMap requieren internet.

## Documentación
README con las secciones: Qué se construye, Cómo correrlo, Arquitectura en texto, Alcance y decisiones de diseño,
Qué queda fuera a propósito, Cómo probar. ADRs: `ADR-001-asignacion-por-bateria`, `ADR-002-telemetria-con-kafka`,
`ADR-003-geofencing-simple`, `ADR-004-fuera-de-alcance`.

## Pruebas
Tests de Go para validación, cálculo de vuelo y armado de filas. `scripts/smoke.sh` recorre una entrega completa
contra el compose y comprueba un fallo por geofencing.

## Queda para quien construye
Nombres de paquetes, detalles visuales, versiones de librerías (las de 0010 como base) y valores de desarrollo,
que van en el compose para no requerir `.env`.
