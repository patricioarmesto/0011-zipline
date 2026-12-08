import { useState } from 'react'
import { type Delivery, type Hub, request, STATUS } from './api.ts'

type Props = {
  hubs: Hub[]
  deliveries: Delivery[]
  selectedID: string | null
  onSelect: (id: string) => void
  onChanged: () => void
}

export default function DeliveryList({ hubs, deliveries, selectedID, onSelect, onChanged }: Props) {
  const [error, setError] = useState('')

  async function dispatch(id: string) {
    setError('')
    onSelect(id)
    try {
      await request(`/deliveries/${id}/dispatch`, { method: 'POST' })
    } catch (e) {
      setError((e as Error).message)
    }
    onChanged()
  }

  return (
    <section className="rounded-lg border border-slate-200 bg-white p-4">
      <h2 className="font-semibold">Entregas</h2>
      {error && (
        <p role="alert" className="text-sm text-red-700">
          {error}
        </p>
      )}
      {deliveries.length === 0 && <p className="mt-2 text-sm text-slate-500">Todavía no hay entregas. Creá la primera.</p>}
      <ul className="mt-2 max-h-96 divide-y divide-slate-100 overflow-y-auto">
        {deliveries.map((d) => (
          <li key={d.id} className={`flex items-center gap-2 py-2 ${d.id === selectedID ? 'bg-slate-100' : ''}`}>
            <button className="flex-1 px-1 text-left text-sm" aria-pressed={d.id === selectedID} onClick={() => onSelect(d.id)}>
              <span className={`mr-2 rounded px-1.5 py-0.5 text-xs font-medium ${STATUS[d.status].badge}`}>{STATUS[d.status].label}</span>
              {hubs.find((h) => h.id === d.hub_id)?.name ?? (d.hub_id || 'Hub automático')} · {d.weight_kg} kg
              <span className="mt-1 block text-xs text-slate-500">
                Dron: {d.drone_id ?? 'sin asignar'} · Batería al despegar: {d.battery_at_takeoff === null ? '—' : `${d.battery_at_takeoff}%`}
              </span>
            </button>
            {d.status === 'assigned' && (
              <button className="rounded bg-blue-600 px-3 py-1 text-xs font-medium text-white" onClick={() => dispatch(d.id)}>
                Despachar
              </button>
            )}
          </li>
        ))}
      </ul>
    </section>
  )
}
