import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, expect, it, vi } from 'vite-plus/test'
import DialogPanel from '../src/DialogPanel.vue'
import { createForm } from '../src/forms.ts'
import { createCopy } from '../src/i18n.ts'
import { notify } from '../src/toast.ts'

vi.mock('../src/toast.ts', () => ({ notify: vi.fn() }))

beforeEach(() => {
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true
  }
  HTMLDialogElement.prototype.close = function () {
    this.open = false
  }
})

function mountLogoPicker(surface: 'modal' | 'drawer') {
  const { msg } = createCopy('en', {})
  const form = createForm({ csrf: '', msg, describe: String, report: vi.fn() })
  const wrapper = mount(DialogPanel, { props: { form, msg } })
  form.show('Create', [{ key: 'logo', label: 'apps.logo', file: true }], { logo: '' }, vi.fn())
  form.danger = surface === 'modal'
  return { form, wrapper }
}

it('keeps local file validation in the dialog without showing a submission toast', async () => {
  const { form, wrapper } = mountLogoPicker('drawer')
  await flushPromises()
  const input = wrapper.get('input[type="file"]')
  const file = new File([new Uint8Array(512 * 1024 + 1)], 'logo.png', { type: 'image/png' })
  Object.defineProperty(input.element, 'files', { value: [file] })
  vi.mocked(notify).mockClear()
  await input.trigger('change')
  expect(wrapper.get('dialog form > p.field').text()).toBe(
    'Choose a PNG, JPEG, WebP, or SVG up to 512 KiB.',
  )
  expect(form.values.logo).toBe('')
  expect(notify).not.toHaveBeenCalled()
  wrapper.unmount()
})

it.each([
  { surface: 'modal' as const, panel: 'modal-dialog' },
  { surface: 'drawer' as const, panel: 'drawer-panel' },
])('keeps the $surface open when the logo picker is cancelled', async ({ surface, panel }) => {
  const { form, wrapper } = mountLogoPicker(surface)
  await flushPromises()

  const input = wrapper.get('input[type="file"]')
  const dialog = wrapper.get('dialog')
  expect(dialog.classes()).toContain(panel)
  expect(dialog.element.open).toBe(true)
  expect(input.attributes('accept')).toBe('image/png,image/jpeg,image/webp,image/svg+xml')

  const pickerCancel = new Event('cancel', { bubbles: true, cancelable: true })
  input.element.dispatchEvent(pickerCancel)
  await flushPromises()
  expect(pickerCancel.defaultPrevented).toBe(false)
  expect(form.open).toBe(true)
  expect(dialog.element.open).toBe(true)

  await dialog.trigger('cancel')
  expect(form.open).toBe(false)
  expect(dialog.element.open).toBe(false)
  wrapper.unmount()
})
