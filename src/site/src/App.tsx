import { assets, criteria, loop, positioning, sides, type Section } from './data/sections'

function Cards({ items }: { items: Section[] }) {
  return (
    <div className="cards">
      {items.map((item) => (
        <article className="card" key={item.title}>
          <h3>{item.title}</h3>
          <p>{item.body}</p>
        </article>
      ))}
    </div>
  )
}

export default function App() {
  return (
    <div className="app">
      <header className="bar">
        <span className="brand">量潮客户支持云</span>
      </header>

      <main>
        <section className="hero">
          <h1>问题留下解决方案，<br />而不是一单归档</h1>
          <p className="lead">{positioning}</p>
        </section>

        <section className="block">
          <h2>一轮服务怎么走</h2>
          <ol className="steps">
            {loop.map((step, i) => (
              <li key={step.title}>
                <span className="step-no">{i + 1}</span>
                <div>
                  <h3>{step.title}</h3>
                  <p>{step.body}</p>
                </div>
              </li>
            ))}
          </ol>
        </section>

        <section className="block">
          <h2>留下什么</h2>
          <Cards items={assets} />
        </section>

        <section className="block">
          <h2>两端分工</h2>
          <Cards items={sides} />
        </section>

        <section className="block">
          <h2>好不好怎么看</h2>
          <ul className="criteria">
            {criteria.map((item) => (
              <li key={item}>{item}</li>
            ))}
          </ul>
        </section>
      </main>

      <footer className="foot">© 2026 量潮科技 · 客户支持云</footer>
    </div>
  )
}
