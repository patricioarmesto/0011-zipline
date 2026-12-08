import { type FormEvent, useState } from 'react'
import { type Delivery, type Dest, type Hub, request } from './api.ts'

const input = 'mt-1 w-full rounded border border-slate-300 bg-white px-2 py-1'

type Props = { hubs: Hub[]; dest: Dest; onDestChange: (d: Dest) => void; onCreated: (id: string) => void }

export default function DeliveryForm({ hubs, dest, onDestChange, onCreated }: Props) {
  const [form, setForm] = useState({ hub_id: '', weight_kg: '1.2' }) // '' = automático
  const hasDest = dest.lat !== '' && dest.lng !== ''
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
          dest_lat: Number(dest.lat),
          dest_lng: Number(dest.lng),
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
          <option value="">Automático (el más cercano)</option>
          {hubs.map((h) => (
            <option key={h.id} value={h.id}>
              {h.name}
            </option>
          ))}
        </select>
      </label>
      <p className="text-sm" aria-live="polite">
        {hasDest ? `Destino: ${dest.lat}, ${dest.lng}` : 'Hacé clic en el mapa para elegir el destino.'}
      </p>
      {/* El mapa no se puede usar con teclado: tipear las coordenadas sigue disponible. */}
      <details className="text-sm">
        <summary className="cursor-pointer text-slate-600">Ingresar coordenadas</summary>
        <div className="mt-2 grid grid-cols-2 gap-2">
          <label>
            Latitud
            <input className={input} type="number" step="any" value={dest.lat} onChange={(e) => onDestChange({ ...dest, lat: e.target.value })} />
          </label>
          <label>
            Longitud
            <input className={input} type="number" step="any" value={dest.lng} onChange={(e) => onDestChange({ ...dest, lng: e.target.value })} />
          </label>
        </div>
      </details>
      <label className="block text-sm">
        Peso (kg)
        <input className={input} type="number" step="any" required value={form.weight_kg} onChange={set('weight_kg')} />
      </label>
      {error && (
        <p role="alert" className="text-sm text-red-700">
          {error}
        </p>
      )}
      <button disabled={sending || !hasDest} className="w-full rounded bg-slate-900 py-2 text-sm font-medium text-white disabled:opacity-50">
        Crear entrega
      </button>
    </form>
  )
}
