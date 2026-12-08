import { useEffect, useState } from 'react'

export type Status = 'queued' | 'assigned' | 'flying' | 'delivered' | 'failed'
// Destino en elaboración: texto, para poder tipearlo a medias.
export type Dest = { lat: string; lng: string }
export const NO_DEST: Dest = { lat: '', lng: '' }
export type Hub = { id: string; name: string; lat: number; lng: number }
export type Delivery = {
  id: string
  hub_id: string
  dest_lat: number
  dest_lng: number
  weight_kg: number
  drone_id: string | null
  status: Status
  battery_at_takeoff: number | null
  created_at: string
}
export type Telemetry = { delivery_id: string; lat: number; lng: number; battery: number; speed: number }

export const STATUS: Record<Status, { label: string; color: string; badge: string }> = {
  queued: { label: 'En cola', color: '#64748b', badge: 'bg-slate-100 text-slate-700' },
  assigned: { label: 'Asignada', color: '#d97706', badge: 'bg-amber-100 text-amber-800' },
  flying: { label: 'En vuelo', color: '#2563eb', badge: 'bg-blue-100 text-blue-800' },
  delivered: { label: 'Entregada', color: '#059669', badge: 'bg-emerald-100 text-emerald-800' },
  failed: { label: 'Fallida', color: '#dc2626', badge: 'bg-red-100 text-red-800' },
}

export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, init)
  const body = await res.json().catch(() => null)
  if (!res.ok) throw new Error(body?.error ?? `Error ${res.status}`)
  return body as T
}

// usePoll pide cada `ms`. Alcanza para la lista y los gráficos, donde un par de
// segundos de atraso no molesta; el WebSocket queda para lo que se mueve.
export function usePoll<T>(path: string, ms: number, initial: T) {
  const [data, setData] = useState<T>(initial)
  const [error, setError] = useState('')
  const [version, setVersion] = useState(0)
  useEffect(() => {
    let alive = true
    let timer: number
    // setTimeout encadenado: nunca hay dos pedidos iguales en vuelo.
    const load = async () => {
      try {
        const next = await request<T>(path)
        if (alive) {
          setData(next)
          setError('')
        }
      } catch (e) {
        if (alive) setError((e as Error).message)
      }
      if (alive) timer = window.setTimeout(load, ms)
    }
    load()
    return () => {
      alive = false
      clearTimeout(timer)
    }
  }, [path, ms, version])
  return { data, error, refresh: () => setVersion((v) => v + 1) }
}
