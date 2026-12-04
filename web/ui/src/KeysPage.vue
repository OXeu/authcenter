<script setup lang="ts">
import Button from '@oxeu/center-common/ui/Button.vue'
import { onMounted } from 'vue'
import DangerActions from './DangerActions.vue'
import DialogPanel from './DialogPanel.vue'
import { createKeysWorkspace, type APIKey } from './workspace.ts'
import type { PageContext } from './page.ts'
const props = defineProps<{ page: PageContext }>()
const { msg } = props.page
const { state, form, refresh, edit, actionsFor } = createKeysWorkspace(props.page)
function scopes(row: APIKey) {
  return row.scopes.map((scope) => msg(`scope.${scope}`)).join(', ') || msg('keys.noScopes')
}
function date(value: string | null) {
  return value ? new Date(value).toLocaleString() : '—'
}
onMounted(refresh)
</script>
<template>
  <section class="card space-y-4">
    <p class="text-sm text-muted-foreground">{{ msg('keys.description') }}</p>
    <div class="flex flex-wrap items-center gap-2">
      <Button :disabled="state.busy" @click="edit()" variant="primary">{{
        msg('common.create')
      }}</Button>
      <Button :disabled="state.busy" @click="refresh" variant="secondary">
        {{ msg('common.refresh') }}
      </Button>
    </div>
    <div class="table-scroll">
      <table class="table" :aria-label="msg('title.keys')" :aria-busy="state.busy">
        <thead>
          <tr>
            <th scope="col">{{ msg('common.name') }}</th>
            <th scope="col">{{ msg('keys.prefix') }}</th>
            <th scope="col">{{ msg('keys.scopes') }}</th>
            <th scope="col">{{ msg('keys.created') }}</th>
            <th scope="col">{{ msg('keys.lastUsed') }}</th>
            <th scope="col">{{ msg('keys.expires') }}</th>
            <th scope="col">{{ msg('common.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in state.rows" :key="row.id">
            <td :data-label="msg('common.name')">{{ row.name }}</td>
            <td :data-label="msg('keys.prefix')"><code>{{ row.prefix }}</code></td>
            <td :data-label="msg('keys.scopes')">{{ scopes(row) }}</td>
            <td :data-label="msg('keys.created')">{{ date(row.created_at) }}</td>
            <td :data-label="msg('keys.lastUsed')">{{ date(row.last_used_at) }}</td>
            <td :data-label="msg('keys.expires')">{{ date(row.expires_at) }}</td>
            <td :data-label="msg('common.actions')">
              <div class="flex flex-wrap items-center gap-1">
                <Button :disabled="state.busy" @click="edit(row)" variant="ghost">
                  {{ msg('common.edit') }}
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
      {{ msg('keys.empty') }}
    </p>
  </section>
  <DialogPanel v-if="form.open" :form="form" :msg="msg" />
</template>
