import { beforeEach, expect, it, vi } from 'vite-plus/test'
import { createWorkspace } from '../src/workspace.ts'
import { createPage } from '../src/page.ts'
import type { PageData } from '../src/data.ts'
import { notify } from '../src/toast.ts'
vi.mock('../src/toast.ts', () => ({ notify: vi.fn() }))
const data = { page: 'applications', lang: 'en', messages: {}, csrf: 'csrf' } as PageData
beforeEach(() =>
  vi.stubGlobal(
    'fetch',
    vi.fn().mockResolvedValue({ ok: true, status: 200, json: async () => ({ clients: [] }) }),
  ),
)
it('creates applications with multiple callbacks and preserves the one-time secret', async () => {
  vi.mocked(fetch).mockResolvedValueOnce({
    ok: true,
    status: 201,
    json: async () => ({ client: { id: 'client' }, client_secret: 'one-time' }),
  } as Response)
  const w = createWorkspace(data, createPage(data))
  w.edit()
  Object.assign(w.form.values, {
    name: 'App',
    homepage: 'https://app.example',
    callbacks: 'https://app.example/callback\nhttp://localhost:3000/callback',
    logo: 'base64',
  })
  await w.form.submit()
  const init = vi.mocked(fetch).mock.calls[0][1]!
  expect(JSON.parse(init.body as string).redirect_uris).toHaveLength(2)
  expect(init.headers).toMatchObject({ 'X-CSRF-Token': 'csrf' })
  expect(w.form.token).toContain('one-time')
  expect(w.form.open).toBe(true)
})
it('edits application metadata without replacing its credentials', async () => {
  const w = createWorkspace(data, createPage(data))
  w.edit({
    id: 'app',
    name: 'Name',
    homepage: 'https://app.example',
    redirect_uris: ['https://app.example/cb'],
    public: false,
  })
  w.form.values.name = 'Renamed'
  await w.form.submit()
  expect(fetch).toHaveBeenCalledWith(
    '/api/v1/clients/app',
    expect.objectContaining({ method: 'PATCH' }),
  )
  expect(w.form.open).toBe(false)
  expect(notify).toHaveBeenCalledWith('success', 'Saved')
})
it('defers deletion until confirmation and preserves failed forms', async () => {
  const w = createWorkspace(data, createPage(data))
  w.actionsFor({ id: 'app', name: 'Name' })[0].request()
  expect(fetch).not.toHaveBeenCalled()
  vi.mocked(fetch).mockRejectedValueOnce(new Error('network'))
  await w.form.submit()
  expect(w.form.open).toBe(true)
  expect(notify).toHaveBeenCalledWith('error', 'Something went wrong', 'Network error, try again.')
  expect(w.form.validationError).toBe('')
  expect(w.form.busy).toBe(false)
})
it('revokes grants through the scoped grants endpoint', async () => {
  const w = createWorkspace(data, createPage(data))
  await w.select('grants')
  w.actionsFor({ id: 'grant', client_id: 'app' })[0].request()
  await w.form.submit()
  expect(fetch).toHaveBeenCalledWith(
    '/api/v1/grants/grant',
    expect.objectContaining({ method: 'DELETE' }),
  )
})
it('confirms user bans with a future expiry and offers unban and deletion', async () => {
  const w = createWorkspace({ ...data, page: 'users', me: { id: 1 } } as PageData, createPage(data))
  const row = { id: 2, name: 'User', email: 'user@example.com', banned: false }
  expect(w.actionsFor({ ...row, id: 1 })).toEqual([])
  w.actionsFor(row)[0].request()
  expect(fetch).not.toHaveBeenCalled()
  w.form.values.until = '2000-01-01T00:00'
  await w.form.submit()
  expect(fetch).not.toHaveBeenCalled()
  expect(w.form.open).toBe(true)
  w.form.values.until = '2099-01-01T00:00'
  await w.form.submit()
  expect(fetch).toHaveBeenCalledWith(
    '/api/v1/users/2/ban',
    expect.objectContaining({ method: 'PUT' }),
  )
  w.actionsFor({ ...row, banned: true })[0].request()
  await w.form.submit()
  expect(fetch).toHaveBeenCalledWith(
    '/api/v1/users/2/ban',
    expect.objectContaining({ method: 'DELETE' }),
  )
  w.actionsFor(row)[1].request()
  await w.form.submit()
  expect(fetch).toHaveBeenCalledWith(
    '/api/v1/users/2',
    expect.objectContaining({ method: 'DELETE' }),
  )
})
it('changes a user role through the row menu after confirmation', async () => {
  const w = createWorkspace({ ...data, page: 'users', me: { id: 1 } } as PageData, createPage(data))
  const row = { id: 2, name: 'User', email: 'user@example.com', role: 'user' }
  const choices = w.editChoices(row)
  expect(choices.map((choice) => choice.value)).toEqual(['user', 'admin'])
  expect(choices[0].selected).toBe(true)
  expect(choices[1].selected).toBe(false)
  w.choose(row, 'user')
  expect(fetch).not.toHaveBeenCalled()
  expect(w.form.open).toBe(false)
  w.choose(row, 'admin')
  expect(fetch).not.toHaveBeenCalled()
  expect(w.form.open).toBe(true)
  expect(w.form.fields).toEqual([])
  await w.form.submit()
  expect(fetch).toHaveBeenCalledWith(
    '/api/v1/users/2',
    expect.objectContaining({ method: 'PATCH', body: JSON.stringify({ role: 'admin' }) }),
  )
})
it('lists client secrets without digests and creates a new one', async () => {
  const w = createWorkspace(data, createPage(data))
  vi.mocked(fetch).mockResolvedValueOnce({
    ok: true,
    status: 200,
    json: async () => ({ secrets: [{ id: 1, created_at: '2026-01-01T00:00:00Z' }] }),
  } as Response)
  await w.manageSecrets({ id: 'app', name: 'App' })
  expect(fetch).toHaveBeenCalledWith(
    '/api/v1/clients/app/secrets',
    expect.objectContaining({ method: 'GET' }),
  )
  expect(w.state.secrets).toHaveLength(1)
  vi.mocked(fetch).mockResolvedValueOnce({
    ok: true,
    status: 201,
    json: async () => ({ client: { id: 'app' }, client_secret: 'second-secret' }),
  } as Response)
  vi.mocked(fetch).mockResolvedValueOnce({
    ok: true,
    status: 200,
    json: async () => ({
      secrets: [
        { id: 1, created_at: '2026-01-01T00:00:00Z' },
        { id: 2, created_at: '2026-01-02T00:00:00Z' },
      ],
    }),
  } as Response)
  w.createSecret()
  await w.form.submit()
  expect(fetch).toHaveBeenCalledWith(
    '/api/v1/clients/app/secrets',
    expect.objectContaining({ method: 'POST' }),
  )
  expect(w.form.token).toContain('second-secret')
  expect(w.state.secrets).toHaveLength(2)
})
it('deletes one client secret through a confirmed action', async () => {
  const w = createWorkspace(data, createPage(data))
  w.state.secretsOf = { id: 'app', name: 'App' }
  vi.mocked(fetch).mockResolvedValueOnce({
    ok: true,
    status: 204,
    json: async () => null,
  } as Response)
  vi.mocked(fetch).mockResolvedValueOnce({
    ok: true,
    status: 200,
    json: async () => ({ secrets: [{ id: 2, created_at: '2026-01-02T00:00:00Z' }] }),
  } as Response)
  w.secretActions({ id: 1, created_at: '2026-01-01T00:00:00Z' })[0].request()
  expect(fetch).not.toHaveBeenCalled()
  await w.form.submit()
  expect(fetch).toHaveBeenCalledWith(
    '/api/v1/clients/app/secrets/1',
    expect.objectContaining({ method: 'DELETE' }),
  )
  expect(w.state.secrets).toHaveLength(1)
})
