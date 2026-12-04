import { afterEach, beforeEach, expect, it } from 'vite-plus/test'
import { flushPromises, mount } from '@vue/test-utils'
import ToastViewport from '@oxeu/center-common/ui/ToastViewport.vue'
import { useToastHost } from '@oxeu/center-common/ui/toast-host.ts'
import { useToastNotifications } from '@oxeu/center-common/ui/toast-state.ts'
import DialogPanel from '../src/DialogPanel.vue'
import { createForm } from '../src/forms.ts'
import { createPage } from '../src/page.ts'
import type { PageData } from '../src/data.ts'
import { notify } from '../src/toast.ts'

beforeEach(() => {
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true
  }
  HTMLDialogElement.prototype.close = function () {
    this.open = false
  }
})
afterEach(() => {
  const state = useToastNotifications()
  for (const item of state.toasts) state.dismiss(item.id)
})

it.each([
  { fields: [], selector: '.dialog-panel' },
  { fields: [{ key: 'name', label: 'common.name' }], selector: '.drawer-panel' },
])('hosts error toasts in $selector until it closes', async ({ fields, selector }) => {
  const viewport = mount(ToastViewport)
  const host = useToastHost()
  const page = createPage({ lang: 'en', messages: {}, csrf: '' } as PageData)
  const form = createForm(page)
  form.show('Save', fields, {}, async () => {
    throw new Error('network')
  })
  const dialog = mount(DialogPanel, { props: { form, msg: page.msg }, attachTo: document.body })
  await flushPromises()
  await form.submit()
  await flushPromises()
  expect(host.target).toBe(dialog.get(selector).element)
  expect(dialog.get('.ui-toast-description').text()).toBe('Network error, try again.')
  expect(dialog.find('form .ui-toast-description').exists()).toBe(false)
  expect(form.open).toBe(true)
  await dialog.get('[data-toast-dismiss]').trigger('click')
  expect(dialog.find('.ui-toast').exists()).toBe(false)
  await dialog.get('button[aria-label="Close"]').trigger('click')
  expect(host.target).toBe('body')
  expect(document.body.querySelector(':scope > .ui-toast-host')).not.toBeNull()
  dialog.unmount()
  viewport.unmount()
  expect(document.body.querySelector('.ui-toast-host')).toBeNull()
})

it('moves the toast host from the drawer to the credential modal and isolates Escape', async () => {
  const viewport = mount(ToastViewport)
  const host = useToastHost()
  const page = createPage({ lang: 'en', messages: {}, csrf: '' } as PageData)
  const form = createForm(page)
  form.show('Create', [{ key: 'name', label: 'common.name' }], {}, async () => {
    form.token = 'credential'
  })
  const dialog = mount(DialogPanel, { props: { form, msg: page.msg }, attachTo: document.body })
  await flushPromises()
  expect(dialog.get<HTMLDialogElement>('.drawer-panel').element.open).toBe(true)
  notify('success', 'Saved')
  await form.submit()
  await flushPromises()
  expect(dialog.find('.drawer-panel').exists()).toBe(false)
  expect(dialog.get<HTMLDialogElement>('.dialog-panel').element.open).toBe(true)
  expect(host.target).toBe(dialog.get('.dialog-panel').element)
  await dialog.get('[data-toast-dismiss]').trigger('keydown', { key: 'Escape' })
  expect(form.open).toBe(true)
  expect(dialog.find('.ui-toast').exists()).toBe(false)
  dialog.unmount()
  await flushPromises()
  expect(host.target).toBe('body')
  viewport.unmount()
})
