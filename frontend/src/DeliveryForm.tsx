import { type FormEvent, useState } from 'react'
import { type Delivery, type Hub, request } from './api.ts'

const input = 'mt-1 w-full rounded border border-slate-300 bg-white px-2 py-1'

export default function DeliveryForm({ hubs, onCreated }: { hubs: Hub[]; onCreated: (id: string) => void }) {
  const [form, setForm] = useState({ hub_id: 'hub-centro', dest_lat: '-34.60', dest_lng: '-58.38', weight_kg: '1.2' })
  const [error, setError] = useState('')
  const [sending, setSending] = useState(false)
  const set = (key: keyof typeof form) => (e: { target: { value: string } }) => setForm({ ...form, [key]: e.target.value })

  async function submit(e: FormEvent) {
    e.preventDefault()
    setSending(true)
    setError('')
    try {
      const d = await request<Delivery>('/deliveries', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        // El peso lo valida el servidor: el navegador solo evita campos vacíos.
        body: JSON.stringify({
          hub_id: form.hub_id,
          dest_lat: Number(form.dest_lat),
          dest_lng: Number(form.dest_lng),
          weight_kg: Number(form.weight_kg),
        }),
      })
      onCreated(d.id)
    } catch (err) {
      setError((err as Error).message)
    } finally {
      setSending(false)
    }
  }

  return (
    <form onSubmit={submit} className="space-y-3 rounded-lg border border-slate-200 bg-white p-4">
      <h2 className="font-semibold">Nueva entrega</h2>
      <label className="block text-sm">
        Hub de origen
        <select className={input} value={form.hub_id} onChange={set('hub_id')}>
          {hubs.map((h) => (
            <option key={h.id} value={h.id}>
              {h.name}
            </option>
          ))}
        </select>
      </label>
      <div className="grid grid-cols-3 gap-2">
        <label className="text-sm">
          Latitud
          <input className={input} type="number" step="any" required value={form.dest_lat} onChange={set('dest_lat')} />
        </label>
        <label className="text-sm">
          Longitud
          <input className={input} type="number" step="any" required value={form.dest_lng} onChange={set('dest_lng')} />
        </label>
        <label className="text-sm">
          Peso (kg)
          <input className={input} type="number" step="any" required value={form.weight_kg} onChange={set('weight_kg')} />
        </label>
      </div>
      {error && (
        <p role="alert" className="text-sm text-red-700">
          {error}
        </p>
      )}
      <button disabled={sending} className="w-full rounded bg-slate-900 py-2 text-sm font-medium text-white disabled:opacity-50">
        Crear entrega
      </button>
    </form>
  )
}
