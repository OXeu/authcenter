import { expect, it } from 'vite-plus/test'
import { useToastNotifications } from '@oxeu/center-common/ui/toast-state.ts'
import { mountToasts, notify, setToastTheme } from '../src/toast.ts'

it('localizes and themes the shared B1 toast state', () => {
  mountToasts('zh-CN', 'nonce', 'light')
  const state = useToastNotifications()
  const id = notify('success', 'saved')
  expect(state.theme).toBe('light')
  expect(state.labels).toEqual({ region: '通知', dismiss: '关闭通知' })
  expect(state.toasts).toContainEqual({ id, type: 'success', title: 'saved', count: 1 })
  setToastTheme('dark')
  expect(state.theme).toBe('dark')
  state.dismiss(id)
})
