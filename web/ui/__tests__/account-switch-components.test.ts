import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, expect, it, vi } from 'vite-plus/test'
import ConsentPage from '../src/ConsentPage.vue'
import LoginPanel from '../src/LoginPanel.vue'
import PageHeader from '../src/PageHeader.vue'
import type { AccountSession, PageData } from '../src/data.ts'
import { createPage } from '../src/page.ts'
import { notify } from '../src/toast.ts'

vi.mock('../src/toast.ts', () => ({ notify: vi.fn() }))

const alice: AccountSession = {
  id: 1,
  name: 'Alice',
  email: 'alice@example.com',
  avatar_url: 'https://images.example.com/alice.png',
  role: 'admin',
  active: true,
}
const bob: AccountSession = {
  id: 2,
  name: 'Bob',
  email: 'bob@example.com',
  role: 'user',
  active: false,
}
const data: PageData = {
  page: 'applications',
  lang: 'en',
  title: 'Applications',
  publicUrl: 'https://cc.test',
  providerName: 'Example',
  nonce: '',
  csrf: 'alice-csrf',
  loggedIn: true,
  isAdmin: true,
  oauthEnabled: true,
  localLogin: true,
  emailLogin: true,
  registration: true,
  me: alice,
  accounts: [alice, bob],
  project: null,
  env: '',
  canWrite: true,
  languageLabel: 'English',
  languages: [{ tag: 'en', label: 'English' }],
  messages: {},
  flash: null,
}
const authorization: NonNullable<PageData['authorization']> = {
  id: 'request & resume',
  client: {
    id: 'example',
    name: 'Example app',
    homepage: 'https://app.example',
    public: false,
    redirect_uris: [],
    scopes: ['email'],
  },
  scopes: ['email'],
  redirect_uri: 'https://app.example/callback',
}
const resume = '/oauth/authorize?request=request%20%26%20resume'

beforeEach(() => {
  vi.clearAllMocks()
  vi.stubGlobal('fetch', vi.fn())
  vi.stubGlobal('location', { assign: vi.fn() })
})

afterEach(() => vi.unstubAllGlobals())

function switchRequest(csrf: string, returnTo?: string) {
  return expect.objectContaining({
    method: 'POST',
    credentials: 'same-origin',
    headers: expect.objectContaining({ 'X-CSRF-Token': csrf, 'X-Authcenter-Request': '1' }),
    body: JSON.stringify({ user_id: bob.id, return_to: returnTo }),
  })
}

function header() {
  return mount(PageHeader, {
    props: { data, msg: createPage(data).msg, title: data.title, theme: 'light' },
  })
}

it('lists the other account and the add link in the existing header menu', async () => {
  vi.mocked(fetch).mockResolvedValueOnce(Response.json({ redirect: '/applications' }))
  const wrapper = header()
  const trigger = wrapper.get('button[aria-label^="Alice "]')
  await trigger.trigger('click')
  const menu = wrapper.get('.account-menu-switcher')
  expect(menu.findAll('button')).toHaveLength(1)
  const item = menu.get('button')
  expect(item.get('.user-avatar').text()).toBe('B')
  expect(item.get('.account-identity-name').text()).toBe('Bob')
  expect(item.get('.account-identity-email').text()).toBe('bob@example.com')
  const link = menu.get('a')
  expect(link.text()).toBe('Add account')
  expect(link.attributes('href')).toBe('/login?add=1')
  await item.trigger('click')
  await flushPromises()
  expect(fetch).toHaveBeenCalledExactlyOnceWith('/auth/accounts/switch', switchRequest(data.csrf))
  expect(location.assign).toHaveBeenCalledWith('/applications')
  wrapper.unmount()
})

it('restores the header switcher after a failed request and reports the failure as a toast', async () => {
  vi.mocked(fetch)
    .mockResolvedValueOnce(Response.json({}, { status: 404 }))
    .mockResolvedValueOnce(Response.json({ redirect: '/applications' }))
  const wrapper = header()
  const trigger = wrapper.get('button[aria-label^="Alice "]')
  await trigger.trigger('click')
  await wrapper.get('.account-menu-switcher button').trigger('click')
  await flushPromises()
  expect(notify).toHaveBeenCalledWith('error', expect.any(String), expect.any(String))
  expect(location.assign).not.toHaveBeenCalled()
  await trigger.trigger('click')
  await wrapper.get('.account-menu-switcher button').trigger('click')
  await flushPromises()
  expect(location.assign).toHaveBeenCalledWith('/applications')
  wrapper.unmount()
})

it.each([true, false])('offers saved accounts on login when loggedIn=%s', async (loggedIn) => {
  let finish!: (response: Response) => void
  vi.mocked(fetch).mockImplementationOnce(() => new Promise((resolve) => (finish = resolve)))
  const login: PageData = {
    ...data,
    page: 'login',
    loggedIn,
    me: loggedIn ? alice : null,
    csrf: loggedIn ? data.csrf : '',
    accounts: [{ ...alice, active: loggedIn }, bob],
  }
  const wrapper = mount(LoginPanel, { props: { data: login, page: createPage(login) } })
  const body = wrapper.get('.auth-body')
  expect(body.get('h3').text()).toBe('Choose an account')
  const [first, second] = body.findAll('li button')
  expect(first!.get('img').attributes('src')).toBe(alice.avatar_url)
  await first!.get('img').trigger('error')
  expect(first!.get('.user-avatar').text()).toBe('A')
  expect(first!.find('.badge').exists()).toBe(loggedIn)
  if (loggedIn) expect(first!.get('.badge').text()).toBe('Active')
  expect(second!.text()).toContain(bob.email)
  expect(body.get('.auth-divider').text()).toBe('Use another account')
  expect(wrapper.get('.auth-actions a').attributes('href')).toBe('/auth/login?add=1')
  expect(wrapper.get('.auth-actions button').text()).toBe('Password login')
  await Promise.all([second!.trigger('click'), second!.trigger('click')])
  expect(fetch).toHaveBeenCalledExactlyOnceWith('/auth/accounts/switch', switchRequest(login.csrf))
  expect(first!.attributes('disabled')).toBeDefined()
  expect(wrapper.get('.auth-actions button').attributes('disabled')).toBeDefined()
  expect(wrapper.get('.auth-actions a').attributes('aria-disabled')).toBe('true')
  finish(Response.json({ redirect: resume }))
  await flushPromises()
  expect(location.assign).toHaveBeenCalledWith(resume)
  wrapper.unmount()
})

it('shows the consenting account and prevents a decision during an account switch', async () => {
  let finish!: (response: Response) => void
  vi.mocked(fetch).mockImplementationOnce(() => new Promise((resolve) => (finish = resolve)))
  const consent: PageData = { ...data, page: 'consent', authorization }
  const wrapper = mount(ConsentPage, { props: { data: consent, page: createPage(consent) } })
  const switcher = wrapper.get('.consent-account')
  const profile = switcher.get('.consent-account-profile')
  expect(profile.text()).toContain(alice.email)
  expect(profile.get('img').attributes('src')).toBe(alice.avatar_url)
  const menu = switcher.get('button[aria-label="Switch account"]')
  await menu.trigger('click')
  expect(switcher.get('.dropdown-panel a').text()).toBe('Use another account')
  expect(switcher.get('.dropdown-panel a').attributes('href')).toBe('/login?add=1')
  const other = switcher.get('.dropdown-panel button')
  expect(other.text()).toContain(bob.email)
  await other.trigger('click')
  expect(fetch).toHaveBeenCalledExactlyOnceWith(
    '/auth/accounts/switch',
    switchRequest(data.csrf, resume),
  )
  expect(menu.attributes('disabled')).toBeDefined()
  expect(switcher.find('.dropdown-panel').exists()).toBe(false)
  const decisions = wrapper.findAll('.auth-actions button')
  expect(decisions).toHaveLength(2)
  expect(decisions.every((button) => button.attributes('disabled') !== undefined)).toBe(true)
  await Promise.all(decisions.map((button) => button.trigger('click')))
  expect(fetch).toHaveBeenCalledTimes(1)
  finish(Response.json({ redirect: resume }))
  await flushPromises()
  expect(location.assign).toHaveBeenCalledWith(resume)
  wrapper.unmount()
})

it('keeps the consent add-account action available when only one account is signed in', async () => {
  const consent: PageData = { ...data, page: 'consent', accounts: [alice], authorization }
  const wrapper = mount(ConsentPage, { props: { data: consent, page: createPage(consent) } })
  const switcher = wrapper.get('.consent-account')
  await switcher.get('button[aria-label="Switch account"]').trigger('click')
  const panel = switcher.get('.dropdown-panel')
  expect(panel.find('button').exists()).toBe(false)
  expect(panel.get('a').attributes('href')).toBe('/login?add=1')
  await panel.trigger('keydown', { key: 'Escape' })
  expect(switcher.find('.dropdown-panel').exists()).toBe(false)
  expect(fetch).not.toHaveBeenCalled()
  wrapper.unmount()
})
