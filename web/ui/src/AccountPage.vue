<script setup lang="ts">
import Button from '@oxeu/center-common/ui/Button.vue'
import { onMounted } from 'vue'
import DialogPanel from './DialogPanel.vue'
import DangerActions from './DangerActions.vue'
import { createAccount } from './account.ts'
import type { PageData } from './data.ts'
import type { PageContext } from './page.ts'
const props = defineProps<{ data: PageData; page: PageContext }>()
const { msg } = props.page
const {
  state,
  form,
  load,
  password,
  email,
  enroll,
  renameDevice,
  actions,
  primaryEmail,
  emailActions,
  canSelectPrimary,
} = createAccount(props.page)
onMounted(load)
</script>
<template>
  <div class="grid gap-3.5" :aria-busy="state.busy">
    <div class="flex justify-end">
      <Button :disabled="state.busy" @click="load" variant="secondary">
        {{ msg('common.refresh') }}
      </Button>
    </div>
    <template v-if="state.ready">
      <section class="card space-y-3">
        <h2 class="font-semibold">{{ msg('account.password') }}</h2>
        <p>{{ msg(state.password_enabled ? 'account.passwordSet' : 'account.passwordUnset') }}</p>
        <p v-if="!state.local_login" class="text-sm text-muted-foreground">
          {{ msg('account.localDisabled') }}
        </p>
        <Button v-if="state.local_login" :disabled="state.busy" @click="password" variant="primary">
          {{ msg('account.setPassword') }}
        </Button>
      </section>
      <section class="card space-y-3">
        <h2 class="font-semibold">{{ msg('users.email') }}</h2>
        <p class="text-sm text-muted-foreground">{{ msg('account.emailHelp') }}</p>
        <ul class="divide-y divide-divider">
          <li
            v-for="address in state.emails"
            :key="address.id"
            class="flex flex-wrap items-center gap-3 py-2 first:pt-0 last:pb-0"
          >
            <span class="wrap-anywhere">{{ address.email }}</span>
            <span v-if="address.primary" class="badge">{{ msg('account.primaryEmail') }}</span>
            <span v-if="!address.verified" class="badge">{{ msg('account.unverifiedEmail') }}</span>
            <Button
              v-if="canSelectPrimary(address)"
              :disabled="state.busy"
              variant="secondary"
              size="sm"
              @click="primaryEmail(address)"
            >
              {{ msg('account.makePrimary') }}
            </Button>
            <DangerActions
              :actions="emailActions(address)"
              :label="msg('common.more')"
              :disabled="state.busy"
            />
          </li>
        </ul>
        <p v-if="!state.email_available" class="text-sm text-muted-foreground">
          {{ msg('account.emailUnavailable') }}
        </p>
        <Button
          v-if="state.email_available"
          :disabled="state.busy"
          @click="email"
          variant="primary"
        >
          {{ msg('account.addEmail') }}
        </Button>
      </section>
      <section class="card space-y-3">
        <h2 class="font-semibold">{{ msg('account.authenticator') }}</h2>
        <p>{{ msg(state.totp_enabled ? 'account.enabled' : 'account.disabled') }}</p>
        <p class="text-sm text-muted-foreground">{{ msg('account.help') }}</p>
        <Button v-if="state.local_login" :disabled="state.busy" @click="enroll" variant="primary">
          {{ msg('account.enable') }}
        </Button>
        <ul class="divide-y divide-divider">
          <li
            v-for="device in state.totp_devices"
            :key="device.id"
            class="flex flex-wrap items-center gap-3 py-2 first:pt-0 last:pb-0"
          >
            <span class="mr-auto wrap-anywhere">{{ device.name }}</span>
            <Button
              :disabled="state.busy"
              variant="secondary"
              size="sm"
              @click="renameDevice(device)"
            >
              {{ msg('account.renameDevice') }}
            </Button>
            <DangerActions
              :actions="actions(device)"
              :label="msg('common.more')"
              :disabled="state.busy"
            />
          </li>
        </ul>
      </section>
    </template>
  </div>
  <DialogPanel v-if="form.open" :form="form" :msg="msg" />
</template>
