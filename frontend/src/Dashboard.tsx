import type { ReactNode } from 'react'
import { Bar, BarChart, Cell, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import { type Status, STATUS, usePoll } from './api.ts'

// Los números salen de ClickHouse, no de la lista: van unos segundos atrás.
export default function Dashboard() {
  const byStatus = usePoll<{ status: Status; count: number }[]>('/api/stats?by-status', 5000, [])
  const byDay = usePoll<{ day: string; count: number }[]>('/api/stats?by-day', 5000, [])
  const duration = usePoll('/api/stats?by-duration', 5000, { avg_sec: 0, delivered: 0 })
  const error = byStatus.error || byDay.error || duration.error

  return (
    <section aria-label="Dashboard" className="grid gap-4 md:grid-cols-3">
      {error && (
        <p role="alert" className="text-sm text-red-700 md:col-span-3">
          Reportes no disponibles: {error}
        </p>
      )}
      <Card title="Entregas por estado" empty={byStatus.data.length === 0}>
        <Chart data={byStatus.data.map((r) => ({ name: STATUS[r.status].label, count: r.count, color: STATUS[r.status].color }))} />
      </Card>
      <Card title="Entregas por día" empty={byDay.data.length === 0}>
        <Chart data={byDay.data.map((r) => ({ name: r.day.slice(5), count: r.count, color: '#0f172a' }))} />
      </Card>
      <Card title="Tiempo promedio de entrega" empty={duration.data.delivered === 0}>
        <div className="flex h-48 flex-col items-center justify-center">
          <strong className="text-4xl">{Math.round(duration.data.avg_sec)} s</strong>
          <span className="text-sm text-slate-500">sobre {duration.data.delivered} entregadas</span>
        </div>
      </Card>
    </section>
  )
}

function Card({ title, empty, children }: { title: string; empty: boolean; children: ReactNode }) {
  return (
    <div className="rounded-lg border border-slate-200 bg-white p-4">
      <h2 className="mb-2 font-semibold">{title}</h2>
      {empty ? <p className="flex h-48 items-center justify-center text-sm text-slate-500">Sin datos todavía</p> : children}
    </div>
  )
}

function Chart({ data }: { data: { name: string; count: number; color: string }[] }) {
  return (
    <ResponsiveContainer width="100%" height={192}>
      <BarChart data={data} margin={{ left: -24 }}>
        <XAxis dataKey="name" fontSize={11} interval={0} />
        <YAxis allowDecimals={false} fontSize={11} />
        <Tooltip />
        <Bar dataKey="count" name="Entregas" maxBarSize={48} isAnimationActive={false}>
          {data.map((d) => (
            <Cell key={d.name} fill={d.color} />
          ))}
        </Bar>
      </BarChart>
    </ResponsiveContainer>
  )
}
