import { afterEach, beforeEach, expect, it, vi } from 'vite-plus/test'
import { flushPromises, mount } from '@vue/test-utils'
import LoginPanel from '../src/LoginPanel.vue'
import AccountPage from '../src/AccountPage.vue'
import ConsentPage from '../src/ConsentPage.vue'
import { createPage } from '../src/page.ts'
import type { PageData } from '../src/data.ts'
vi.mock('../src/toast.ts', () => ({ notify: vi.fn() }))
const data = {
  page: 'login',
  lang: 'en',
  messages: {},
  csrf: 'csrf',
  localLogin: true,
  emailLogin: true,
  registration: true,
  oauthEnabled: true,
} as PageData
const qrCode =
  'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAusB9Wl6vCEAAAAASUVORK5CYII='
const reply = (body: unknown) => ({ ok: true, status: 200, json: async () => body }) as Response
beforeEach(() => {
  vi.stubGlobal('fetch', vi.fn())
  vi.stubGlobal('location', { assign: vi.fn() })
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true
  }
  HTMLDialogElement.prototype.close = function () {
    this.open = false
  }
})
afterEach(() => vi.unstubAllGlobals())
it('keeps password and verification inputs in the shared dialog until both factors succeed', async () => {
  vi.mocked(fetch)
    .mockResolvedValueOnce(reply({ methods: ['totp', 'email'] }))
    .mockResolvedValueOnce(reply({ redirect: '/oauth/authorize?request=resume' }))
  const wrapper = mount(LoginPanel, { props: { data, page: createPage(data) } })
  await wrapper.get('.auth-actions button').trigger('click')
  expect(wrapper.find('.auth-card dialog').exists()).toBe(false)
  await wrapper.get('dialog input[type="email"]').setValue('alice@example.com')
  await wrapper.get('dialog input[type="password"]').setValue('correct horse battery')
  await wrapper.get('dialog form').trigger('submit')
  await flushPromises()
  expect(wrapper.get('dialog').element.open).toBe(true)
  expect(wrapper.get('dialog').text()).toContain('Two-step verification')
  expect(wrapper.get('dialog').text()).toContain('Send email code')
  expect(location.assign).not.toHaveBeenCalled()
  await wrapper.get('dialog input').setValue('123456')
  await wrapper.get('dialog form').trigger('submit')
  await flushPromises()
  expect(fetch).toHaveBeenLastCalledWith(
    '/auth/local/verify',
    expect.objectContaining({ body: JSON.stringify({ method: 'totp', code: '123456' }) }),
  )
  expect(location.assign).toHaveBeenCalledWith('/oauth/authorize?request=resume')
  wrapper.unmount()
})
it('shows the enrollment QR code and manual key in the dialog and verifies before enabling', async () => {
  vi.mocked(fetch)
    .mockResolvedValueOnce(
      reply({
        totp_enabled: false,
        password_enabled: true,
        local_login: true,
        email_available: true,
      }),
    )
    .mockResolvedValueOnce(
      reply({
        request: 'request',
        secret: 'SECRET',
        uri: 'otpauth://totp/example',
        qr_code: qrCode,
      }),
    )
    .mockResolvedValueOnce({ ok: true, status: 204 } as Response)
    .mockResolvedValueOnce(reply({ totp_enabled: true, password_enabled: true }))
  const wrapper = mount(AccountPage, { props: { data, page: createPage(data) } })
  await flushPromises()
  await wrapper
    .findAll('button')
    .find((button) => button.text() === 'Set up authenticator')!
    .trigger('click')
  await wrapper.get('input[type="password"]').setValue('correct horse battery')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(wrapper.get('dialog').text()).toContain('SECRET')
  expect(wrapper.get('dialog').text()).toContain('Scan this QR code')
  expect(wrapper.get('dialog img').attributes('src')).toBe(qrCode)
  expect(wrapper.get('dialog img').attributes('alt')).toBe('Authenticator setup QR code')
  expect(wrapper.findAll('img')).toHaveLength(1)
  expect(wrapper.get('dialog').text()).not.toContain('otpauth://')
  await wrapper.get('input').setValue('123456')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(wrapper.find('dialog').exists()).toBe(false)
  expect(wrapper.text()).toContain('Authenticator enabled')
  expect(wrapper.find('img').exists()).toBe(false)
  expect(wrapper.text()).not.toContain('SECRET')
  wrapper.unmount()
})
it('submits consent once and follows the validated server callback', async () => {
  let finish!: (response: Response) => void
  vi.mocked(fetch).mockImplementation(
    () =>
      new Promise((resolve) => {
        finish = resolve
      }),
  )
  const consent = {
    ...data,
    authorization: {
      id: 'request',
      client: {
        id: 'app',
        name: 'Example',
        homepage: '',
        has_logo: false,
        redirect_uris: [],
        scopes: [],
        public: false,
      },
      scopes: ['profile'],
      redirect_uri: 'https://app.example/callback',
    },
  }
  const wrapper = mount(ConsentPage, { props: { data: consent, page: createPage(consent) } })
  expect(wrapper.get('.consent-fallback').text()).toBe('E')
  expect(wrapper.find('.consent-logo').exists()).toBe(false)
  const approve = wrapper.get('.auth-actions .btn-primary')
  await Promise.all([approve.trigger('click'), approve.trigger('click')])
  expect(fetch).toHaveBeenCalledTimes(1)
  expect(approve.attributes('disabled')).toBeDefined()
  finish(reply({ redirect: 'https://app.example/callback?code=code' }))
  await flushPromises()
  expect(location.assign).toHaveBeenCalledWith('https://app.example/callback?code=code')
  wrapper.unmount()
})

it.each([
  ['cursor://anysphere.cursor-mcp/oauth/callback', true],
  ['cursor://anysphere.cursor-mcp/oauth/callback', false],
  ['another-app://custom-host/oauth/callback', true],
  ['http://desktop.example:8787/callback', true],
] as const)('returns dynamic consent to %s (approve=%s)', async (callback, approve) => {
  const redirect = `${callback}?${approve ? 'code=one' : 'error=access_denied'}&state=state`
  vi.mocked(fetch).mockResolvedValueOnce(reply({ redirect }))
  const consent: PageData = {
    ...data,
    authorization: {
      id: 'dynamic-request',
      client: {
        id: 'dynamic-client',
        name: 'Cursor',
        homepage: '',
        public: true,
        dynamic: true,
        redirect_uris: [callback],
        scopes: ['mcp'],
      },
      scopes: ['mcp'],
      redirect_uri: callback,
    },
  }
  const wrapper = mount(ConsentPage, { props: { data: consent, page: createPage(consent) } })
  expect(wrapper.get('.consent-meta-mono').text()).toBe(callback)
  expect(wrapper.get('.consent-fallback').text()).toBe('C')
  expect(wrapper.find('.consent-logo').exists()).toBe(false)
  const button = wrapper.get(
    approve ? '.auth-actions .btn-primary' : '.auth-actions .btn-secondary',
  )
  await button.trigger('click')
  await flushPromises()
  expect(fetch).toHaveBeenCalledWith(
    '/oauth/authorize',
    expect.objectContaining({
      body: JSON.stringify({ request: 'dynamic-request', approve }),
    }),
  )
  expect(location.assign).toHaveBeenCalledWith(redirect)
  wrapper.unmount()
})

it('renders one branded auth card with OAuth, password and registration actions', async () => {
  const wrapper = mount(LoginPanel, { props: { data, page: createPage(data) } })
  expect(wrapper.findAll('.auth-card')).toHaveLength(1)
  const brand = wrapper.get('.auth-brand')
  expect(brand.text()).toBe('AuthCenter')
  expect(brand.get('img').attributes('src')).toBe('/static/brand/icon-32.webp')
  expect(wrapper.findAll('.auth-actions')).toHaveLength(1)
  expect(wrapper.get('.auth-card h2').text()).toBe('Sign in')
  expect(wrapper.get('.auth-subtitle').text()).toBe(
    'Sign in to manage applications, authorizations and account security.',
  )
  expect(wrapper.get('.auth-divider').text()).toBe('or')
  const link = wrapper.get('.auth-actions a')
  expect(link.attributes('href')).toBe('/auth/login')
  expect(link.classes()).toContain('btn-primary')
  expect(link.classes()).toContain('btn-normal')
  expect(link.classes()).not.toContain('btn-lg')
  expect(wrapper.findAll('.auth-actions button')).toHaveLength(1)
  const password = wrapper.get('.auth-actions button')
  expect(password.text()).toBe('Password login')
  expect(password.classes()).toContain('btn-secondary')
  expect(password.classes()).toContain('btn-normal')
  const footer = wrapper.get('.auth-foot')
  expect(footer.get('.auth-foot-text').text()).toBe('No account yet?')
  const register = footer.get('button')
  expect(register.text()).toBe('Create account')
  expect(register.classes()).toContain('btn-ghost')
  expect(register.classes()).toContain('btn-sm')
  await register.trigger('click')
  expect(wrapper.get('dialog h2').text()).toBe('Create account')
  expect(wrapper.find('.auth-foot dialog').exists()).toBe(false)
  wrapper.unmount()
})

it('omits the registration footer when local login is disabled', () => {
  const oauthOnly = { ...data, localLogin: false, registration: true, emailLogin: true }
  const wrapper = mount(LoginPanel, { props: { data: oauthOnly, page: createPage(oauthOnly) } })
  expect(wrapper.find('.auth-foot').exists()).toBe(false)
  expect(wrapper.findAll('button').map((button) => button.text())).not.toContain('Create account')
  wrapper.unmount()
})

it('promotes password login and omits the divider and footer on a local-only instance', async () => {
  const localOnly = { ...data, oauthEnabled: false, registration: false }
  const wrapper = mount(LoginPanel, { props: { data: localOnly, page: createPage(localOnly) } })
  expect(wrapper.find('.auth-divider').exists()).toBe(false)
  expect(wrapper.find('.auth-foot').exists()).toBe(false)
  expect(wrapper.find('.auth-actions a').exists()).toBe(false)
  const password = wrapper.get('.auth-actions button')
  expect(password.text()).toBe('Password login')
  expect(password.classes()).toContain('btn-primary')
  await password.trigger('click')
  expect(wrapper.get('dialog h2').text()).toBe('Password login')
  expect(wrapper.find('.auth-foot').exists()).toBe(false)
  wrapper.unmount()
})

it('shows consent context and lays actions side by side with Decline first', () => {
  const consent: PageData = {
    ...data,
    page: 'consent',
    me: { id: 1, name: 'Alice', email: 'alice@example.com', role: 'user' },
    authorization: {
      id: 'request',
      client: {
        id: 'app',
        name: 'Example',
        homepage: 'https://app.example',
        public: false,
        dynamic: false,
        redirect_uris: [],
        scopes: [],
      },
      scopes: ['profile', 'email'],
      redirect_uri: 'https://app.example/callback',
    },
  }
  const wrapper = mount(ConsentPage, { props: { data: consent, page: createPage(consent) } })
  const card = wrapper.get('.consent-card')
  const eyebrow = card.get('.consent-eyebrow')
  expect(eyebrow.text()).toBe('Authorize application')
  expect(eyebrow.get('img').attributes('src')).toBe('/static/brand/icon-32.webp')
  expect(card.text()).toContain('Example')
  expect(card.get('.consent-origin').text()).toBe('https://app.example')
  expect(card.text()).toContain('Your name and avatar')
  expect(card.text()).toContain('Your email address')
  expect(card.text()).toContain('Signed in as')
  expect(card.get('.account-identity-name').text()).toBe('Alice')
  expect(card.get('.account-identity-email').text()).toBe('alice@example.com')
  expect(card.text()).toContain('Callback URL')
  expect(card.findAll('.consent-meta-mono').map((value) => value.text())).toEqual([
    'https://app.example/callback',
  ])
  const actions = card.get('.auth-actions.auth-actions-row')
  const buttons = actions.findAll('button')
  expect(buttons.map((button) => button.text())).toEqual(['Decline', 'Authorize'])
  expect(buttons[0]?.classes()).toEqual(expect.arrayContaining(['btn-secondary', 'btn-normal']))
  expect(buttons[1]?.classes()).toEqual(expect.arrayContaining(['btn-primary', 'btn-normal']))
  wrapper.unmount()
})
