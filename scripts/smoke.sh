#!/usr/bin/env bash
# Recorre el sistema entero por la misma puerta que el navegador (:3000).
# Cada corrida deja un dron de Hub Sur en maintenance (la prueba de
# geofencing): para empezar de cero, `docker compose down -v`.
set -euo pipefail
BASE=${BASE:-http://localhost:3000}

fail() { echo "FALLÓ: $*" >&2; exit 1; }
ok() { echo "ok: $*"; }
post() { curl -s -o /tmp/zipline-smoke -w '%{http_code}' -H 'Content-Type: application/json' -d "$1" "$BASE/deliveries"; }
field() { grep -o "\"$1\":\"[^\"]*\"" | head -1 | cut -d'"' -f4; }
# La lista es un array plano: se corta en un objeto por línea.
status_of() { curl -s "$BASE/deliveries" | tr '{' '\n' | grep "\"id\":\"$1\"" | field status; }
wait_for() { # id estado segundos
  for _ in $(seq "$3"); do [ "$(status_of "$1")" = "$2" ] && return 0; sleep 1; done
  fail "la entrega $1 no llegó a $2 (está en $(status_of "$1"))"
}
fly() { # body estado_final
  [ "$(post "$1")" = 201 ] || fail "no pude crear: $(cat /tmp/zipline-smoke)"
  local id; id=$(field id < /tmp/zipline-smoke)
  wait_for "$id" assigned 30
  curl -sf -X POST "$BASE/deliveries/$id/dispatch" >/dev/null || fail "dispatch de $id"
  wait_for "$id" "$2" 90
}

for _ in $(seq 60); do curl -sf "$BASE/health" >/dev/null && break; sleep 1; done
curl -sf "$BASE/health" >/dev/null || fail "$BASE no responde"
ok "health"

[ "$(post '{"hub_id":"hub-centro","dest_lat":-34.60,"dest_lng":-58.38,"weight_kg":2.5}')" = 400 ] || fail "2.5 kg tenía que dar 400"
ok "peso inválido → 400"

fly '{"hub_id":"hub-norte","dest_lat":-34.575,"dest_lng":-58.44,"weight_kg":1.2}' delivered
ok "entrega corta → delivered"

fly '{"dest_lat":-34.665,"dest_lng":-58.43,"weight_kg":1}' delivered
curl -s "$BASE/deliveries" | tr '{' '\n' | grep '"dest_lat":-34.665' | grep -q '"hub_id":"hub-sur"' || fail "tenía que salir de Hub Sur"
ok "sin hub elegido → sale del más cercano"

# Desde Hub Sur: así no se gasta la flota del hub que el formulario trae elegido.
fly '{"hub_id":"hub-sur","dest_lat":-34.75,"dest_lng":-58.43,"weight_kg":1}' failed
ok "fuera de CABA → failed (geofencing)"

for _ in $(seq 30); do
  stats=$(curl -s "$BASE/api/stats?by-status")
  [[ $stats == *'"delivered"'* && $stats == *'"failed"'* ]] && break
  sleep 1
done
[[ $stats == *'"delivered"'* && $stats == *'"failed"'* ]] || fail "reportes: $stats"
ok "reportes: $stats"
