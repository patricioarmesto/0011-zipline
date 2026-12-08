# ADR-001: asignación de dron por batería

Estado: aceptado.

## Contexto

Una entrega necesita un dron que llegue al destino. Puede haber varios, uno o
ninguno, en hubs a distinta distancia y con distinta carga. Un dron que sale sin
batería suficiente se cae con el paquete.

## Decisión

Un worker (`assigner`) revisa cada 5 s las entregas en `queued`, de la más vieja
a la más nueva. Si la entrega trae `hub_id`, busca solo ahí; si no, recorre los
hubs del más cercano al más lejano. En cada hub elige el dron `available` con más
batería, siempre que tenga al menos el mayor entre 30% y los segundos de vuelo
(1 punto por segundo). Entrega y dron cambian en una misma transacción, con
`FOR UPDATE SKIP LOCKED`. Si no hay candidato, la entrega sigue en `queued`.

La API rechaza con 400 un destino al que no se llega ni con 100%.

## Consecuencias

La asignación puede tardar hasta 5 s, y un viaje largo puede esperar a que un
dron se recargue. La falla por batería deja de ocurrir en el uso normal; el
simulador la sigue controlando. El peso no afecta el consumo, y el dron de un hub
lejano vuela desde su hub, sin pasar por el más cercano.
