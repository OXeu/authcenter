<script setup lang="ts">
import Button from '@oxeu/center-common/ui/Button.vue'
import ModalDialog from '@oxeu/center-common/ui/ModalDialog.vue'
import DropdownMenu from '@oxeu/center-common/ui/DropdownMenu.vue'
import { computed, onMounted } from 'vue'
import DangerActions from './DangerActions.vue'
import DialogPanel from './DialogPanel.vue'
import { createWorkspace } from './workspace.ts'
import type { PageData } from './data.ts'
import type { PageContext } from './page.ts'
const props = defineProps<{ data: PageData; page: PageContext; title: string }>()
const { data, page } = props
const { msg } = page
const {
  state,
  form,
  refresh,
  select,
  edit,
  editChoices,
  choose,
  actionsFor,
  manageSecrets,
  closeSecrets,
  createSecret,
  secretActions,
} = createWorkspace(data, page)
const choiceEditor = computed(() => data.page === 'users')
const applications = computed(() => data.page === 'applications')
const clients = computed(() => applications.value && state.tab === 'clients')
const columns = computed(() =>
  !applications.value
    ? ['name', 'email', 'role', 'banned', 'banned_until']
    : clients.value
      ? ['name', 'id', 'homepage', 'redirect_uris']
      : ['client_id', 'scope'],
)
const labels: Record<string, string> = {
  name: 'common.name',
  id: 'apps.clientId',
  homepage: 'apps.homepage',
  redirect_uris: 'apps.callbacks',
  client_id: 'apps.clientId',
  scope: 'apps.scopes',
  email: 'users.email',
  role: 'users.role',
  banned: 'users.status',
  banned_until: 'users.bannedUntil',
}
function cell(row: Record<string, any>, column: string) {
  if (column === 'banned') return msg(row.banned ? 'users.banned' : 'users.active')
  if (column === 'banned_until')
    return row.banned_until ? new Date(row.banned_until).toLocaleString() : '—'
  if (column === 'role') return msg(`role.${row[column]}`)
  return Array.isArray(row[column]) ? row[column].join('\n') : row[column]
}
function logo(row: Record<string, any>) {
  return `/applications/${encodeURIComponent(row.id)}/logo`
}
function showLogo(row: Record<string, any>, column: string) {
  return clients.value && column === 'name' && row.has_logo
}
function canEdit(row: Record<string, any>) {
  return !applications.value || (clients.value && !row.dynamic)
}
function canManageSecrets(row: Record<string, any>) {
  return clients.value && !row.public && !row.dynamic
}
const secretsTitle = computed(() => `${msg('apps.secrets')}: ${state.secretsOf?.name ?? ''}`)
onMounted(refresh)
</script>
<template>
  <section class="card space-y-4">
    <p v-if="applications" class="text-sm text-muted-foreground">
      {{ msg('apps.description') }}
    </p>
    <div class="flex flex-wrap items-center gap-2">
      <template v-if="applications">
        <Button
          :data-active="clients"
          :aria-pressed="clients"
          :disabled="state.busy"
          @click="select('clients')"
          variant="ghost"
          size="sm"
        >
          {{ msg('apps.clients') }}
        </Button>
        <Button
          :data-active="!clients"
          :aria-pressed="!clients"
          :disabled="state.busy"
          @click="select('grants')"
          variant="ghost"
          size="sm"
        >
          {{ msg('apps.grants') }}
        </Button>
      </template>
      <div class="ml-auto flex flex-wrap gap-2">
        <Button :disabled="state.busy" @click="refresh" variant="secondary">
          {{ msg('common.refresh') }}
        </Button>
        <Button v-if="clients" :disabled="state.busy" @click="edit()" variant="primary">
          {{ msg('common.create') }}
        </Button>
      </div>
    </div>
    <div class="table-scroll">
      <table class="table" :aria-label="title" :aria-busy="state.busy">
        <thead>
          <tr>
            <th v-for="column in columns" :key="column" scope="col">{{ msg(labels[column]) }}</th>
            <th scope="col">{{ msg('common.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in state.rows" :key="row.id">
            <td v-for="column in columns" :key="column" :data-label="msg(labels[column])">
              <img
                v-if="showLogo(row, column)"
                :src="logo(row)"
                alt=""
                width="32"
                height="32"
                class="mb-2 rounded-sm"
              />
              <span class="whitespace-pre-wrap break-all">{{ cell(row, column) }}</span>
            </td>
            <td :data-label="msg('common.actions')">
              <div class="flex flex-wrap items-center gap-1">
                <DropdownMenu
                  v-if="choiceEditor"
                  :disabled="state.busy"
                  :label="msg('common.edit')"
                >
                  <Button
                    v-for="choice in editChoices(row)"
                    :key="choice.value"
                    :aria-pressed="choice.selected"
                    :data-active="choice.selected"
                    :disabled="state.busy"
                    @click="choose(row, choice.value)"
                    variant="ghost"
                    block
                    align="start"
                  >
                    {{ choice.label }}
                  </Button>
                </DropdownMenu>
                <Button
                  v-else-if="canEdit(row)"
                  :disabled="state.busy"
                  @click="edit(row)"
                  variant="ghost"
                >
                  {{ msg('common.edit') }}
                </Button>
                <Button
                  v-if="canManageSecrets(row)"
                  :disabled="state.busy"
                  @click="manageSecrets(row)"
                  variant="ghost"
                >
                  {{ msg('apps.secrets') }}
                </Button>
                <DangerActions
                  :actions="actionsFor(row)"
                  :label="msg('common.more')"
                  :disabled="state.busy"
                />
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <p v-if="!state.busy && !state.rows.length" class="px-3 py-2 text-sm text-muted-foreground">
      {{ msg('apps.empty') }}
    </p>
  </section>
  <ModalDialog
    v-if="state.secretsOf"
    open
    :title="secretsTitle"
    :busy="state.busy"
    :close-label="msg('common.close')"
    @close="closeSecrets"
  >
    <div class="space-y-3">
      <table class="table" :aria-label="msg('apps.secrets')" :aria-busy="state.busy">
        <thead>
          <tr>
            <th scope="col">{{ msg('apps.secretId') }}</th>
            <th scope="col">{{ msg('apps.secretCreated') }}</th>
            <th scope="col">{{ msg('common.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="secret in state.secrets" :key="secret.id">
            <td :data-label="msg('apps.secretId')">{{ secret.id }}</td>
            <td :data-label="msg('apps.secretCreated')">
              {{ new Date(secret.created_at).toLocaleString() }}
            </td>
            <td :data-label="msg('common.actions')">
              <DangerActions
                :actions="secretActions(secret)"
                :label="msg('common.more')"
                :disabled="state.busy"
              />
            </td>
          </tr>
        </tbody>
      </table>
      <div class="flex flex-wrap justify-end gap-2">
        <Button :disabled="state.busy" @click="createSecret" variant="primary">
          {{ msg('apps.addSecret') }}
        </Button>
        <Button :disabled="state.busy" @click="closeSecrets" variant="ghost">
          {{ msg('common.cancel') }}
        </Button>
      </div>
    </div>
  </ModalDialog>
  <DialogPanel v-if="form.open" :form="form" :msg="msg" />
</template>
