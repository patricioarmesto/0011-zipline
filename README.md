# 0011-zipline — ¿Cómo funciona Zipline?

Curso **¿Cómo funciona...?** · Nivel: Avanzado · 16 mar 2027

## Qué se construye

Un mini Zipline que corre en tu máquina: se piden entregas a puntos de CABA, un
worker les asigna un dron de uno de tres hubs según cercanía y batería, un simulador lo hace
volar y el mapa lo sigue en vivo. Un dashboard resume lo que pasó.

Una entrega recorre `queued → assigned → flying → delivered | failed`.

Stack: Go, TypeScript + React + Vite + Tailwind + Leaflet + Recharts, Postgres,
Redis, Kafka (KRaft), ClickHouse y Docker Compose.

## Cómo correrlo

```sh
docker compose up
```

Abrí <http://localhost:3000>. La primera vez tarda unos minutos en construir.
Necesitás Docker con Compose v2, el puerto 3000 libre e internet (los mapas son
de OpenStreetMap).

1. Hacé clic en el mapa para elegir el destino y creá la entrega. Nace en
   **En cola**.
2. En unos 5 s pasa a **Asignada**. Apretá **Despachar**.
3. Seleccionala y mirá el dron moverse.

Para ver las fallas:

- **Geofencing:** con **Ingresar coordenadas**, desde Hub Sur, destino
  `-34.75, -58.43` (sale de CABA).
- **Batería:** el asignador no entrega un dron que no llegue, así que hay que
  provocarla. Creá una entrega, esperá a que quede **Asignada**, descargá el dron
  y despachá:

  ```sh
  docker compose exec postgres psql -U zipline -c "UPDATE drones SET battery = 2 WHERE status = 'busy'"
  ```

  El viaje tiene que durar más de 2 s (más de 300 m desde el hub).

Un dron que falla queda en mantenimiento y no vuelve. Para restaurar la flota y
borrar los datos: `docker compose down -v`.

## Arquitectura en texto

```
navegador ──► frontend (nginx :3000) ──► api ──► Postgres
                       │                  ▲ ▲        ▲  ▲
                       │      WebSocket ──┘ │        │  │
                       │                  Redis   assigner (cada 5 s)
                       │                    ▲        │
                       │                    └── simulator (cada 1 s)
                       │                             │
                       │      Kafka: deliveries.events · telemetry.events
                       │                             │
                       └──► reports ◄────────────────┘
                              └──► ClickHouse
```

| Servicio | Responsabilidad |
|---|---|
| `api` | Crear, listar y despachar entregas; posición actual; WebSocket |
| `assigner` | Asignar drones y recargar los disponibles |
| `simulator` | Calcular posición y batería, geofencing, cerrar vuelos |
| `reports` | Copiar eventos a ClickHouse y responder el dashboard |
| `frontend` | Servir React y repartir las rutas entre `api` y `reports` |

Los servicios Go no se llaman entre sí: se coordinan por Postgres (estado) y
Kafka (eventos). Comparten una sola imagen con cuatro binarios.

- **Postgres** es la fuente de verdad: entregas y drones.
- **Kafka** lleva los cambios de estado y la telemetría.
- **Redis** guarda el último punto de cada dron, con TTL de 10 s.
- **ClickHouse** es una copia para reportes.

### Endpoints

| Método y ruta | Qué hace |
|---|---|
| `GET /health` | 200 |
| `GET /hubs` | Los tres hubs |
| `POST /deliveries` | `{hub_id, dest_lat, dest_lng, weight_kg}` → 201; 400 si `weight_kg` no está en (0, 2] o ningún dron llega. Sin `hub_id`, elige el sistema |
| `GET /deliveries` | Las últimas 100 |
| `POST /deliveries/:id/dispatch` | `assigned → flying`; 404 o 409 |
| `GET /drones/:id/position` | Última posición en Redis; 404 si venció |
| `GET /ws?delivery_id=` | Telemetría en vivo |
| `GET /api/stats?by-status` | Entregas por estado |
| `GET /api/stats?by-day` | Entregas por día |
| `GET /api/stats?by-duration` | Tiempo promedio de entrega |

## Alcance y decisiones de diseño

- **La entrega nace en `queued`.** El request guarda y responde; asignar es
  trabajo de un worker que puede esperar y reintentar.
- **Asignación por cercanía y batería** ([ADR-001](docs/adr/ADR-001-asignacion-por-bateria.md)):
  sin hub elegido, el más cercano al destino y después el siguiente; dentro del
  hub, el dron con más carga. Tiene que alcanzarle para el viaje, mínimo 30%.
- **Telemetría por Kafka** ([ADR-002](docs/adr/ADR-002-telemetria-con-kafka.md)):
  un productor, dos lectores independientes.
- **Geofencing rectangular** ([ADR-003](docs/adr/ADR-003-geofencing-simple.md)).
- **Cuatro servicios.** Cada responsabilidad se puede detener y mirar por
  separado: probá `docker compose stop assigner` y creá una entrega.
- **Simulador sin memoria.** La posición se calcula desde la hora de despegue;
  reiniciarlo no pierde vuelos.
- **Tiempo simulado.** 150 m/s y 1 punto de batería por segundo, para que un
  viaje de 3 km dure unos 20 s.
- **Recarga en el hub.** Los drones disponibles suman 10 puntos cada 5 s. Al
  terminar un viaje el dron se considera de vuelta en su hub.
- **Reportes por último estado.** `deliveries_report` tiene una fila por cambio
  de estado; las consultas agrupan por entrega antes de contar.
- **Credenciales de desarrollo en el compose.** Solo el puerto 3000 se publica,
  y en `127.0.0.1`.

No hay autenticación: es una demo local.

## Qué queda fuera a propósito

Quedan fuera de alcance a propósito: vuelo real, control de tráfico aéreo, clima
real, optimización de ruta con grafos, Transactional Outbox, Dead Letter Topic,
Exactly-Once, Schema Registry, manejo fino de rebalancing y monitoreo de
producción. El detalle de cada uno está en
[ADR-004](docs/adr/ADR-004-fuera-de-alcance.md).

## Cómo probar

```sh
go test ./...              # lógica, sin servicios
./scripts/test-store.sh    # reglas de asignación contra un Postgres real
docker compose up -d --build
./scripts/smoke.sh         # de punta a punta por localhost:3000
```

Cada corrida de `smoke.sh` deja un dron de Hub Sur en mantenimiento. Con los dos
fuera de servicio, las entregas de ese hub quedan en cola y la prueba falla:
`docker compose down -v` restaura la flota.

Para mirar por dentro:

```sh
docker compose logs -f assigner simulator
docker compose exec redis redis-cli keys 'drone:*'
docker compose exec kafka /opt/kafka/bin/kafka-console-consumer.sh \
  --bootstrap-server localhost:9092 --topic telemetry.events
docker compose exec postgres psql -U zipline -c 'SELECT * FROM drones ORDER BY id'
```
