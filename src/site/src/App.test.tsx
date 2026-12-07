import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import App from './App'

describe('客户支持云门户', () => {
  it('摆出服务循环四段', () => {
    render(<App />)
    for (const title of ['工单', '工作日志', '客户确认', '解决方案']) {
      expect(screen.getAllByRole('heading', { name: title }).length).toBeGreaterThan(0)
    }
  })

  it('两端分工写在页面上，不混着说', () => {
    render(<App />)
    expect(screen.getByRole('heading', { name: '库存' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: '货架' })).toBeInTheDocument()
  })

  it('判据不写关单数', () => {
    render(<App />)
    expect(screen.queryByText(/关单数/)).not.toBeInTheDocument()
    expect(screen.getByText('解决方案被取用的次数')).toBeInTheDocument()
  })
})
