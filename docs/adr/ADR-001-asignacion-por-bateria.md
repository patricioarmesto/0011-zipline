# ADR-001: asignación de dron por batería

Estado: aceptado.

## Contexto

Una entrega necesita un dron de su hub. Puede haber varios, uno o ninguno, y la
carga de cada uno es distinta. Un dron que sale con poca batería puede caerse
con el paquete.

## Decisión

Un worker (`assigner`) revisa cada 5 s las entregas en `queued`, de la más vieja
a la más nueva. Elige, del mismo hub, el dron `available` con más batería y al
menos 30%. Entrega y dron cambian en una misma transacción, con
`FOR UPDATE SKIP LOCKED`. Si no hay candidato, la entrega sigue en `queued`.

## Consecuencias

La asignación puede tardar hasta 5 s. El mínimo de 30% no garantiza que alcance
para cualquier destino: un viaje largo puede quedarse sin batería, y se ve como
`failed`. Calcular la autonomía según distancia y peso sería el paso siguiente.
El peso no afecta el consumo.
