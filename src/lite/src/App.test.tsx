import { describe, expect, it } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import App from './App'

describe('客户支持云轻端', () => {
  it('列出今天的工单', () => {
    render(<App />)
    expect(screen.getByText('代金券怎么用、怎么挣')).toBeInTheDocument()
  })

  it('展开工单时四栏位齐全', () => {
    render(<App />)
    fireEvent.click(screen.getByText('代金券怎么用、怎么挣'))
    for (const label of ['问了什么', '答了什么', '依据', '结局']) {
      expect(screen.getByText(label)).toBeInTheDocument()
    }
  })

  it('四格结局都摆出来，不把后三格藏掉', () => {
    render(<App />)
    for (const outcome of ['已确认', '超时', '客户不回', '转出']) {
      expect(screen.getAllByText(outcome).length).toBeGreaterThan(0)
    }
  })
})
