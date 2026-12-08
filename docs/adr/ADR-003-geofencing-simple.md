# ADR-003: geofencing simple

Estado: aceptado.

## Contexto

Un dron no puede salir de la zona autorizada.

## Decisión

La zona es un rectángulo que aproxima CABA: latitud -34.705 a -34.527, longitud
-58.531 a -58.335. El simulador lo comprueba en cada tick. Si el dron sale, la
entrega pasa a `failed`, el dron a `maintenance` y queda un log `GEOFENCE`.

La API acepta destinos fuera de la zona: el control se ejerce en vuelo, que es lo
que este módulo muestra.

## Consecuencias

El rectángulo incluye un poco de río y de conurbano. Un polígono real, con zonas
prohibidas, y el rechazo al crear la entrega son mejoras naturales. El dron en
`maintenance` no vuelve solo.
