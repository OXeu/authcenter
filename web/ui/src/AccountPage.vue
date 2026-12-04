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
  <div class="account-page" :aria-busy="state.busy">
    <div class="account-toolbar">
      <Button :disabled="state.busy" @click="load" variant="secondary">
        {{ msg('common.refresh') }}
      </Button>
    </div>
    <template v-if="state.ready">
      <section class="card account-card">
        <h2 class="account-heading">{{ msg('account.password') }}</h2>
        <p>{{ msg(state.password_enabled ? 'account.passwordSet' : 'account.passwordUnset') }}</p>
        <p v-if="!state.local_login" class="account-description">
          {{ msg('account.localDisabled') }}
        </p>
        <Button v-if="state.local_login" :disabled="state.busy" @click="password" variant="primary">
          {{ msg('account.setPassword') }}
        </Button>
      </section>
      <section class="card account-card">
        <h2 class="account-heading">{{ msg('users.email') }}</h2>
        <p class="account-description">{{ msg('account.emailHelp') }}</p>
        <ul class="account-items">
          <li v-for="address in state.emails" :key="address.id" class="account-item">
            <span class="account-email">{{ address.email }}</span>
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
        <p v-if="!state.email_available" class="account-description">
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
      <section class="card account-card">
        <h2 class="account-heading">{{ msg('account.authenticator') }}</h2>
        <p>{{ msg(state.totp_enabled ? 'account.enabled' : 'account.disabled') }}</p>
        <p class="account-description">{{ msg('account.help') }}</p>
        <Button v-if="state.local_login" :disabled="state.busy" @click="enroll" variant="primary">
          {{ msg('account.enable') }}
        </Button>
        <ul class="account-items">
          <li v-for="device in state.totp_devices" :key="device.id" class="account-item">
            <span class="account-device-name">{{ device.name }}</span>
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
