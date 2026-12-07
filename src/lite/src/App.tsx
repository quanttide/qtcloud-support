import { useState } from 'react'
import { outcomes, tickets, type Ticket } from './data/tickets'

function LogFields({ ticket }: { ticket: Ticket }) {
  const rows: [string, string][] = [
    ['问了什么', ticket.asked],
    ['答了什么', ticket.answered],
    ['依据', ticket.basis],
    ['结局', ticket.outcome],
  ]
  return (
    <dl className="fields">
      {rows.map(([label, value]) => (
        <div className="field" key={label}>
          <dt>{label}</dt>
          <dd>{value}</dd>
        </div>
      ))}
    </dl>
  )
}

export default function App() {
  const [openNo, setOpenNo] = useState<string | null>(null)

  return (
    <div className="app">
      <header className="bar">
        <span className="brand">客户支持云 · 轻端</span>
        <span className="tag">原型 · 种子数据已脱敏</span>
      </header>

      <main className="page">
        <h1 className="title">今天的工单</h1>

        <div className="outcomes">
          {outcomes.map((o) => (
            <span className="outcome" key={o}>
              {o}
            </span>
          ))}
        </div>

        <ul className="list">
          {tickets.map((t) => {
            const open = openNo === t.no
            return (
              <li key={t.no} className={open ? 'item item-open' : 'item'}>
                <button
                  className="item-head"
                  aria-expanded={open}
                  onClick={() => setOpenNo(open ? null : t.no)}
                >
                  <span className="item-no">{t.no}</span>
                  <span className="item-title">{t.title}</span>
                  <span className="item-meta">{t.customer}</span>
                  <span className={`badge badge-${t.outcome}`}>{t.outcome}</span>
                </button>
                {open ? <LogFields ticket={t} /> : null}
              </li>
            )
          })}
        </ul>
      </main>

      <footer className="foot">工作日志只增不改；更正靠追加一条并指向被更正的那条。</footer>
    </div>
  )
}
