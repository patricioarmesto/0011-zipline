import L from 'leaflet'
import { useEffect, useRef, useState } from 'react'
import { type Delivery, type Dest, type Hub, request, STATUS, type Telemetry } from './api.ts'

// Marcadores dibujados por Leaflet (círculos): no dependen de imágenes.
const dot = (lat: number, lng: number, color: string, radius: number) =>
  L.circleMarker([lat, lng], { radius, color: '#fff', weight: 2, fillColor: color, fillOpacity: 1 })

type Props = { hubs: Hub[]; delivery: Delivery | null; dest: Dest; onPick: (d: Dest) => void }

export default function MapView({ hubs, delivery, dest, onPick }: Props) {
  const el = useRef<HTMLDivElement>(null)
  const map = useRef<L.Map>()
  const layer = useRef<L.LayerGroup>()
  const drone = useRef<L.CircleMarker>()
  const [telemetry, setTelemetry] = useState<Telemetry | null>(null)
  const hub = hubs.find((h) => h.id === delivery?.hub_id)

  useEffect(() => {
    const m = L.map(el.current!).setView([-34.615, -58.43], 12)
    L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
      attribution: '&copy; OpenStreetMap',
      maxZoom: 19,
    }).addTo(m)
    // Un clic elige el destino. 5 decimales son alrededor de 1 m.
    m.on('click', (e: L.LeafletMouseEvent) => {
      const { lat, lng } = e.latlng.wrap()
      onPick({ lat: lat.toFixed(5), lng: lng.toFixed(5) })
    })
    map.current = m
    layer.current = L.layerGroup().addTo(m)
    return () => void m.remove()
  }, [])

  useEffect(() => {
    const group = L.layerGroup(hubs.map((h) => dot(h.lat, h.lng, '#0f172a', 9).bindTooltip(h.name, { permanent: true }))).addTo(map.current!)
    return () => void group.remove()
  }, [hubs])

  useEffect(() => {
    if (dest.lat === '' || dest.lng === '') return
    const marker = dot(Number(dest.lat), Number(dest.lng), '#7c3aed', 8)
      .bindTooltip('Nuevo destino', { permanent: true })
      .addTo(map.current!)
    return () => void marker.remove()
  }, [dest.lat, dest.lng])

  // La ruta: recta del hub al destino (sin optimización, a propósito).
  useEffect(() => {
    const g = layer.current!
    g.clearLayers()
    drone.current = undefined
    if (!delivery) return
    // Una entrega automática todavía en cola no tiene hub: se ve solo el destino.
    const route: L.LatLngTuple[] = [[delivery.dest_lat, delivery.dest_lng]]
    if (hub) {
      route.unshift([hub.lat, hub.lng])
      L.polyline(route, { color: '#2563eb', dashArray: '6' }).addTo(g)
    }
    dot(delivery.dest_lat, delivery.dest_lng, STATUS[delivery.status].color, 7).bindTooltip('Destino').addTo(g)
    map.current!.fitBounds(route, { padding: [60, 60], maxZoom: 14 })
    // Solo al cambiar de entrega o de estado: si no, cada poll reencuadraría.
  }, [delivery?.id, delivery?.status, hub?.id])

  // Posición en vivo: primero el último punto de Redis, después el WebSocket.
  useEffect(() => {
    setTelemetry(null)
    if (!delivery?.drone_id || delivery.status !== 'flying') return
    let alive = true
    let ws: WebSocket
    let retry: number
    request<Telemetry>(`/drones/${delivery.drone_id}/position`)
      .then((t) => {
        // El dron pudo haber cambiado de entrega; y el socket manda más nuevo.
        if (alive && t.delivery_id === delivery.id) setTelemetry((prev) => prev ?? t)
      })
      .catch(() => {})
    const connect = () => {
      ws = new WebSocket(`${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/ws?delivery_id=${delivery.id}`)
      ws.onmessage = (e) => setTelemetry(JSON.parse(e.data))
      ws.onclose = () => {
        if (alive) retry = window.setTimeout(connect, 2000)
      }
    }
    connect()
    return () => {
      alive = false
      clearTimeout(retry)
      ws.close()
    }
  }, [delivery?.id, delivery?.status])

  useEffect(() => {
    if (!telemetry) return
    drone.current ??= dot(telemetry.lat, telemetry.lng, '#f97316', 8).bindTooltip('Dron', { permanent: true }).addTo(layer.current!)
    drone.current.setLatLng([telemetry.lat, telemetry.lng])
  }, [telemetry])

  return (
    <section className="relative min-h-[32rem] overflow-hidden rounded-lg border border-slate-200">
      <div ref={el} className="absolute inset-0 z-0 !cursor-crosshair" aria-label="Mapa de hubs y rutas" />
      <p className="absolute bottom-3 left-3 z-10 rounded bg-white/95 px-3 py-1 text-sm shadow">
        {!delivery && 'Elegí una entrega para ver su ruta'}
        {delivery && !telemetry && `${STATUS[delivery.status].label}${delivery.status === 'flying' ? ': esperando posición…' : ''}`}
        {telemetry && `En vuelo · batería ${telemetry.battery}% · ${telemetry.speed} m/s`}
      </p>
    </section>
  )
}
