import type { PageData } from '../src/data.ts'
import { describe, it, expect, vi, beforeEach } from 'vite-plus/test'
import { mount, flushPromises } from '@vue/test-utils'
import App from '../src/App.vue'
import DialogPanel from '../src/DialogPanel.vue'
import { createForm } from '../src/forms.ts'
import { createPage } from '../src/page.ts'
import { notify, mountToasts, setToastTheme } from '../src/toast.ts'
vi.mock('../src/toast.ts', () => ({
  notify: vi.fn(),
  mountToasts: vi.fn(),
  setToastTheme: vi.fn(),
}))
const data: PageData = {
  publicUrl: '',
  providerName: '',
  nonce: '',
  oauthEnabled: false,
  localLogin: false,
  emailLogin: false,
  registration: false,
  flash: null,
  env: '',
  project: null,
  page: 'applications',
  title: 'title.applications',
  lang: 'en',
  messages: { 'title.applications': 'Projects' },
  loggedIn: true,
  me: { id: 1, email: '', name: 'Admin', role: 'admin' },
  isAdmin: true,
  canWrite: true,
  languages: [
    { tag: 'en', label: 'English' },
    { tag: 'zh-CN', label: '中文' },
  ],
  languageLabel: 'English',
  csrf: 'csrf',
}
beforeEach(() => {
  localStorage.clear()
  vi.stubGlobal(
    'fetch',
    vi.fn().mockResolvedValue({
      ok: true,
      status: 200,
      json: async () => ({
        clients: [
          {
            id: 'billing',
            name: 'Billing',
            homepage: 'https://example.com',
            redirect_uris: ['https://example.com/callback'],
          },
        ],
      }),
    }),
  )
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true
  }
  HTMLDialogElement.prototype.close = function () {
    this.open = false
  }
})
describe('Vue pages', () => {
  it('renders applications safely and opens the shared creation dialog', async () => {
    const wrapper = mount(App, { props: { data } })
    await vi.dynamicImportSettled()
    await flushPromises()
    expect(wrapper.get('table').text()).toContain('Billing')
    expect(wrapper.get('table').find('img').exists()).toBe(false)
    expect(wrapper.find('script').exists()).toBe(false)
    await wrapper
      .findAll('button')
      .find((b) => b.text() === 'Create')!
      .trigger('click')
    await vi.dynamicImportSettled()
    await flushPromises()
    await vi.dynamicImportSettled()
    await flushPromises()
    expect(wrapper.get('dialog').classes()).toContain('drawer-panel')
    const submit = wrapper.get<HTMLButtonElement>('.drawer-footer button[type=submit]')
    expect(submit.element.form).toBe(wrapper.get('.drawer-content form').element)
    expect(wrapper.get('dialog').element.open).toBe(true)
    expect(wrapper.findAll('dialog input')).toHaveLength(3)
    expect(wrapper.findAll('dialog input[required]')).toHaveLength(1)
    expect(wrapper.findAll('main input:not(dialog input)')).toHaveLength(0)
    wrapper.unmount()
  })
  it('lists dynamic OAuth clients without editable metadata or a missing logo', async () => {
    vi.mocked(fetch).mockResolvedValueOnce({
      ok: true,
      status: 200,
      json: async () => ({
        clients: [
          {
            id: 'cursor',
            name: 'Cursor',
            dynamic: true,
            homepage: '',
            redirect_uris: ['cursor://anysphere.cursor-mcp/oauth/callback'],
          },
        ],
      }),
    } as Response)
    const wrapper = mount(App, { props: { data } })
    await vi.dynamicImportSettled()
    await flushPromises()
    const table = wrapper.get('table')
    expect(table.text()).toContain('Cursor')
    expect(table.find('img').exists()).toBe(false)
    expect(table.findAll('button').some((button) => button.text() === 'Edit')).toBe(false)
    await table
      .findAll('button')
      .find((button) => button.text() === 'More')!
      .trigger('click')
    expect(wrapper.find('[data-danger-action="deleteClient"]').exists()).toBe(true)
    wrapper.unmount()
  })
  it('requires More and confirmation before deleting, and allows cancellation', async () => {
    const wrapper = mount(App, { props: { data } })
    await vi.dynamicImportSettled()
    await flushPromises()
    const calls = vi.mocked(fetch).mock.calls.length
    expect(wrapper.find('[data-danger-action]').exists()).toBe(false)
    const more = wrapper.findAll('button').find((button) => button.text().startsWith('More'))!
    await more.trigger('click')
    await more.trigger('keydown', { key: 'Escape' })
    expect(wrapper.find('[data-danger-action]').exists()).toBe(false)
    await more.trigger('click')
    const action = wrapper.get('[data-danger-action="deleteClient"]')
    expect(action.classes()).toContain('btn-danger')
    await action.trigger('click')
    await vi.dynamicImportSettled()
    await flushPromises()
    expect(vi.mocked(fetch).mock.calls).toHaveLength(calls)
    expect(wrapper.get('dialog').element.open).toBe(true)
    expect(wrapper.get('dialog button[type="submit"]').classes()).toContain('btn-danger')
    await wrapper.get('dialog button[type="button"]').trigger('click')
    expect(vi.mocked(fetch).mock.calls).toHaveLength(calls)
    await more.trigger('click')
    await wrapper.get('[data-danger-action="deleteClient"]').trigger('click')
    await wrapper.get('dialog form').trigger('submit')
    await vi.dynamicImportSettled()
    await flushPromises()
    expect(fetch).toHaveBeenCalledWith(
      '/api/v1/clients/billing',
      expect.objectContaining({ method: 'DELETE' }),
    )
    wrapper.unmount()
  })
  it('allows regular users to manage their own applications and preserves language links', async () => {
    const wrapper = mount(App, {
      props: {
        data: {
          ...data,
          canWrite: false,
          isAdmin: false,
          me: { id: 1, email: '', name: 'User', role: 'user' },
        },
      },
    })
    await vi.dynamicImportSettled()
    await flushPromises()
    expect(wrapper.findAll('button').some((b) => b.text() === 'Create')).toBe(true)
    expect(wrapper.find('a[href="/users"]').exists()).toBe(false)
    await wrapper.get('.workspace-utilities button[aria-controls]').trigger('click')
    expect(wrapper.find('a[href="/language?lang=zh-CN"]').exists()).toBe(true)
    wrapper.unmount()
  })
  it('reports a disabled login using a toast', async () => {
    const wrapper = mount(App, {
      props: { data: { ...data, page: 'login', loggedIn: false, oauthEnabled: false } },
    })
    await vi.dynamicImportSettled()
    await flushPromises()
    expect(notify).toHaveBeenCalledWith('info', 'OAuth is not configured on this server.')
    expect(wrapper.find('a[href="/auth/login"]').exists()).toBe(false)
    expect(wrapper.get('.workspace-shell').attributes('data-mode')).toBe('auth')
    expect(wrapper.find('main .auth-card').exists()).toBe(true)
    expect(wrapper.find('.workspace-auth-utilities').exists()).toBe(true)
    wrapper.unmount()
  })
  it('switches page, dialog and toast themes from the header and restores the choice', async () => {
    localStorage.setItem('ac_theme', 'dark')
    const wrapper = mount(App, { props: { data } })
    await vi.dynamicImportSettled()
    await flushPromises()
    expect(wrapper.attributes('data-theme')).toBe('dark')
    expect(mountToasts).toHaveBeenLastCalledWith('en', '', 'dark')
    await wrapper.get('button[aria-label="Light mode"]').trigger('click')
    expect(wrapper.attributes('data-theme')).toBe('light')
    expect(setToastTheme).toHaveBeenLastCalledWith('light')
    expect(localStorage.getItem('ac_theme')).toBe('light')
    await wrapper
      .findAll('button')
      .find((b) => b.text() === 'Create')!
      .trigger('click')
    await vi.dynamicImportSettled()
    await flushPromises()
    await vi.dynamicImportSettled()
    await flushPromises()
    expect(wrapper.get('dialog').element.closest('[data-theme]')!.getAttribute('data-theme')).toBe(
      'light',
    )
    expect(wrapper.find('button[aria-label="Dark mode"]').exists()).toBe(true)
    wrapper.unmount()
    const restored = mount(App, { props: { data } })
    expect(restored.attributes('data-theme')).toBe('light')
    restored.unmount()
  })
  it('shows the name in the full-width account trigger and shares the avatar fallback', async () => {
    const avatarUrl = 'https://images.example.com/avatar.png'
    const wrapper = mount(App, {
      props: { data: { ...data, me: { ...data.me!, name: 'Alex', avatar_url: avatarUrl } } },
    })
    const account = wrapper.get('.workspace-account .dropdown')
    expect(account.classes()).toContain('dropdown-block')
    const trigger = account.get('button[aria-label="Alex Admin"]')
    expect(trigger.classes()).toContain('btn-block')
    expect(trigger.get('.btn-label').text()).toBe('Alex')
    const avatar = trigger.get('.user-avatar')
    expect(avatar.attributes('aria-label')).toBe('Alex Admin')
    expect(avatar.get('img').attributes('src')).toBe(avatarUrl)
    expect(avatar.get('img').attributes('referrerpolicy')).toBe('no-referrer')
    await trigger.trigger('click')
    const menu = wrapper.get('.dropdown-content')
    expect(menu.get('.user-avatar img').attributes('src')).toBe(avatarUrl)
    await avatar.get('img').trigger('error')
    expect(avatar.find('img').exists()).toBe(false)
    expect(avatar.text()).toBe('A')
    expect(menu.find('.user-avatar img').exists()).toBe(false)
    expect(menu.get('.user-avatar').text()).toBe('A')
    wrapper.unmount()
  })
  it.each([
    ['admin', 'Admin'],
    ['user', 'User'],
  ])('shows the %s role as plain text and limits account links to admins', async (role, label) => {
    const wrapper = mount(App, {
      props: { data: { ...data, isAdmin: role === 'admin', me: { ...data.me!, role } } },
    })
    expect(wrapper.find('a[href="/account"]').exists()).toBe(false)
    expect(wrapper.find('nav a[href="/users"]').exists()).toBe(role === 'admin')
    await wrapper.get('.workspace-account button').trigger('click')
    const menu = wrapper.get('.dropdown-content')
    const roleLabel = menu.get('p.text-muted-foreground')
    expect(roleLabel.text()).toBe(label)
    expect(roleLabel.element.parentElement?.querySelector('i, .badge')).toBeNull()
    expect(menu.find('a[href="/account"]').exists()).toBe(true)
    expect(menu.find('a[href="/users"]').exists()).toBe(role === 'admin')
    expect(menu.find('a[href="/settings"]').exists()).toBe(role === 'admin')
    expect(menu.find('.dropdown').exists()).toBe(false)
    expect(menu.get('[data-danger-action="signOut"]').text()).toBe('Sign out')
    wrapper.unmount()
  })
  it.each([
    ['en', 'Users', 'Security', 'Admin'],
    ['zh-CN', '用户管理', '安全设置', '管理员'],
  ])(
    'puts localized admin navigation in the docs account menu for %s',
    async (lang, users, keys, role) => {
      const wrapper = mount(App, {
        props: { data: { ...data, page: 'docs', docPage: 'api', lang } },
        attachTo: document.body,
      })
      const header = wrapper.get('header')
      expect(header.find('nav a[href="/account"]').exists()).toBe(false)
      expect(header.get('nav a[href="/applications"]').text()).toBe('Projects')
      expect(header.get('nav a[href="/users"]').text()).toBe(users)
      expect(header.get('nav [aria-current="page"]').attributes('href')).toBe('/docs/')
      const trigger = header.get<HTMLButtonElement>(`button[aria-label="Admin ${role}"]`)
      trigger.element.focus()
      await trigger.trigger('click')
      const menu = header.get('.dropdown-content')
      expect(menu.get('a[href="/account"]').text()).toBe(keys)
      expect(menu.get('a[href="/users"]').text()).toBe(users)
      expect(menu.get('.text-muted-foreground').text()).toBe(role)
      await menu.get('a[href="/users"]').trigger('keydown', { key: 'Escape' })
      expect(header.find('.dropdown-content').exists()).toBe(false)
      expect(document.activeElement).toBe(trigger.element)
      expect(trigger.attributes('aria-expanded')).toBe('false')
      wrapper.unmount()
    },
  )
  it('uses the shared header and saved theme on public docs without workspace requests', async () => {
    localStorage.setItem('ac_theme', 'dark')
    vi.mocked(notify).mockClear()
    const wrapper = mount(App, {
      props: {
        data: {
          ...data,
          page: 'docs',
          docPage: 'api',
          title: 'nav.docs',
          loggedIn: false,
          isAdmin: false,
          canWrite: false,
          me: null,
        },
      },
    })
    await vi.dynamicImportSettled()
    await flushPromises()
    expect(fetch).not.toHaveBeenCalled()
    expect(notify).not.toHaveBeenCalled()
    expect(wrapper.attributes('data-theme')).toBe('dark')
    expect(wrapper.get('.workspace-shell').attributes('data-mode')).toBe('docs')
    expect(wrapper.get('header img').attributes('src')).toBe('/static/brand/icon-32.webp')
    const sidebar = wrapper.get('.workspace-sidebar nav')
    expect(sidebar.attributes('aria-label')).toBe('Main')
    expect(sidebar.findAll('a').map((link) => link.attributes('href'))).toEqual(['/docs/'])
    expect(sidebar.get('a').attributes('aria-current')).toBe('page')
    const docs = wrapper.get('aside.workspace-docs-nav')
    expect(docs.get('h2').text()).toBe('Documentation')
    const nav = docs.get('nav[aria-label="Documentation navigation"]')
    expect(nav.findAll('a').map((link) => link.attributes('href'))).toEqual([
      '/docs/',
      '/docs/api',
      '/docs/mcp',
      '/docs/configuration',
      '/docs/security',
    ])
    expect(nav.get('[aria-current="page"]').attributes('href')).toBe('/docs/api')
    expect(docs.get('footer a').attributes('href')).toBe('/docs/api.md')
    await wrapper.get('button[aria-label="Collapse sidebar"]').trigger('click')
    expect(wrapper.get('.workspace-shell').attributes('data-sidebar-collapsed')).toBe('true')
    expect(nav.get('[aria-current="page"]').attributes('href')).toBe('/docs/api')
    expect(wrapper.find('main').exists()).toBe(false)
    expect(wrapper.find('dialog').exists()).toBe(false)
    expect(wrapper.classes()).not.toContain('min-h-screen')
    await wrapper.get('button[aria-label="Light mode"]').trigger('click')
    expect(localStorage.getItem('ac_theme')).toBe('light')
    wrapper.unmount()
  })
  it('marks the active sidebar link and restores the localized collapse preference', async () => {
    const props = { data: { ...data, page: 'users' as const, lang: 'zh-CN' } }
    const wrapper = mount(App, { props })
    expect(wrapper.get('.workspace-shell').attributes('data-mode')).toBe('workspace')
    expect(wrapper.get('nav [aria-current="page"]').attributes('href')).toBe('/users')
    expect(wrapper.get('nav a[href="/docs/"] i').classes()).toContain('ri-book-open-line')
    await wrapper.get('button[aria-label="收起侧边栏"]').trigger('click')
    expect(wrapper.get('.workspace-shell').attributes('data-sidebar-collapsed')).toBe('true')
    wrapper.unmount()
    const restored = mount(App, { props })
    await flushPromises()
    await restored.get('button[aria-label="展开侧边栏"]').trigger('click')
    expect(restored.get('.workspace-shell').attributes('data-sidebar-collapsed')).toBe('false')
    restored.unmount()
  })
  it('keeps local file validation in the dialog without showing a submission toast', async () => {
    const page = createPage(data)
    const form = createForm(page)
    form.show('Create', [{ key: 'logo', label: 'apps.logo', file: true }], { logo: '' }, vi.fn())
    const wrapper = mount(DialogPanel, { props: { form, msg: page.msg } })
    const input = wrapper.get('input[type="file"]')
    const file = new File([new Uint8Array(512 * 1024 + 1)], 'logo.png', { type: 'image/png' })
    Object.defineProperty(input.element, 'files', { value: [file] })
    vi.mocked(notify).mockClear()
    await input.trigger('change')
    expect(wrapper.get('dialog form > p.field').text()).toBe('Choose a PNG or JPEG up to 512 KiB.')
    expect(form.values.logo).toBe('')
    expect(notify).not.toHaveBeenCalled()
    wrapper.unmount()
  })
  it.each([
    { fields: [], surface: 'modal' },
    { fields: [{ key: 'name', label: 'common.name' }], surface: 'drawer' },
  ])('blocks repeated submit and Escape in a busy $surface', async ({ fields }) => {
    const form = createForm(createPage(data))
    let finish!: () => void
    const action = vi.fn(
      () =>
        new Promise<void>((resolve) => {
          finish = resolve
        }),
    )
    const wrapper = mount(DialogPanel, { props: { form, msg: (id: string) => id } })
    form.show('Save', fields, {}, action)
    await vi.dynamicImportSettled()
    await flushPromises()
    const pending = form.submit()
    await form.submit()
    const dialog = wrapper.get('dialog')
    const cancel = new Event('cancel', { cancelable: true })
    dialog.element.dispatchEvent(cancel)
    expect(cancel.defaultPrevented).toBe(true)
    await dialog.trigger('click')
    expect(dialog.get('button[aria-label="common.close"]').attributes('disabled')).toBeDefined()
    expect(form.open).toBe(true)
    expect(action).toHaveBeenCalledTimes(1)
    finish()
    await pending
    await vi.dynamicImportSettled()
    await flushPromises()
    expect(wrapper.get('dialog').element.open).toBe(false)
    wrapper.unmount()
  })
})
