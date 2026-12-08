# ADR-004: qué queda fuera de alcance a propósito

Estado: aceptado.

## Contexto

El objetivo es seguir una entrega de punta a punta y entender por qué existe cada
pieza. Todo lo que no ayuda a eso agrega código que hay que leer.

## Decisión

Quedan fuera de alcance a propósito:

| Tema | Qué haría falta en producción |
|---|---|
| Vuelo real | Autopiloto, sensores, aterrizaje y regreso |
| Control de tráfico aéreo | Separación entre drones y permisos de vuelo |
| Clima real | Viento y lluvia afectando autonomía y despegue |
| Optimización de ruta con grafos | Rutas que esquiven zonas; hoy es una recta |
| Transactional Outbox | Guardar y publicar el evento sin poder perderlo |
| Dead Letter Topic | Apartar eventos que no se pueden procesar |
| Exactly-Once | Hoy los reportes toleran repetidos agrupando por entrega |
| Schema Registry | Versionar el contrato de los eventos |
| Manejo fino de rebalancing | Varias particiones y consumidores |
| Monitoreo de producción | Métricas, trazas y alertas |

## Consecuencias

Si Kafka no está disponible justo después de un cambio de estado, Postgres queda
bien y los reportes se pierden ese evento. Es el costo de no tener Outbox.
