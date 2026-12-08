import { useState } from 'react'
import { type Delivery, type Dest, type Hub, NO_DEST, usePoll } from './api.ts'
import Dashboard from './Dashboard.tsx'
import DeliveryForm from './DeliveryForm.tsx'
import DeliveryList from './DeliveryList.tsx'
import MapView from './MapView.tsx'

export default function App() {
  // Los hubs vienen de la API: así hay un solo lugar donde están sus coordenadas.
  const hubs = usePoll<Hub[]>('/hubs', 60_000, [])
  const deliveries = usePoll<Delivery[]>('/deliveries', 2000, [])
  const [selectedID, setSelectedID] = useState<string | null>(null)
  // El destino lo comparten el mapa (donde se elige) y el formulario (que lo manda).
  const [dest, setDest] = useState<Dest>(NO_DEST)
  const selected = deliveries.data.find((d) => d.id === selectedID) ?? null

  return (
    <main className="mx-auto max-w-7xl space-y-4 p-4">
      <header>
        <h1 className="text-2xl font-bold">Mini Zipline</h1>
        <p className="text-sm text-slate-600">Entregas con drones simulados en CABA</p>
      </header>
      {deliveries.error && (
        <p role="alert" className="rounded bg-red-100 p-2 text-sm text-red-800">
          No pude actualizar las entregas: {deliveries.error}
        </p>
      )}
      <div className="grid gap-4 lg:grid-cols-[26rem_1fr]">
        <div className="space-y-4">
          <DeliveryForm
            hubs={hubs.data}
            dest={dest}
            onDestChange={setDest}
            onCreated={(id) => {
              setDest(NO_DEST)
              setSelectedID(id)
              deliveries.refresh()
            }}
          />
          <DeliveryList
            hubs={hubs.data}
            deliveries={deliveries.data}
            selectedID={selectedID}
            onSelect={setSelectedID}
            onChanged={deliveries.refresh}
          />
        </div>
        <MapView hubs={hubs.data} delivery={selected} dest={dest} onPick={setDest} />
      </div>
      <Dashboard />
    </main>
  )
}
