<script setup lang="ts">
import { computed, ref } from 'vue'
import AuthCard from '@oxeu/center-common/ui/AuthCard.vue'
import Button from '@oxeu/center-common/ui/Button.vue'
import { navigateDocument } from '@oxeu/center-common/ui/navigation.ts'
import AccountIdentity from './AccountIdentity.vue'
import DialogPanel from './DialogPanel.vue'
import { createForm } from './forms.ts'
import { notify } from './toast.ts'
import { api, switchAccount } from './core.ts'
import type { PageData } from './data.ts'
import type { PageContext } from './page.ts'
const props = defineProps<{ data: PageData; page: PageContext }>()
const { msg } = props.page
const form = createForm(props.page)
const brandIcon = {
  src: '/static/brand/icon-32.webp',
  srcset: '/static/brand/icon-64.webp 2x, /static/brand/icon-128.webp 4x',
}
const switching = ref(false)
const hasAccounts = computed(() => Boolean(props.data.accounts?.length))
const hasLoginOptions = computed(() => props.data.oauthEnabled || props.data.localLogin)
const oauthHref = computed(() =>
  props.data.addAccount || hasAccounts.value ? '/auth/login?add=1' : '/auth/login',
)
const oauthLabel = computed(() =>
  msg('login.github', { ProviderName: props.data.providerName || msg('login.providerFallback') }),
)
const canRegister = computed(() =>
  Boolean(props.data.localLogin && props.data.registration && props.data.emailLogin),
)
const passwordVariant = computed(() => (props.data.oauthEnabled ? 'secondary' : 'primary'))
const activeLabel = (active: boolean) => (active ? msg('accounts.active') : undefined)
async function selectAccount(userID: number) {
  if (switching.value) return
  switching.value = true
  try {
    const result = await switchAccount(userID, props.data.csrf)
    navigateDocument(result.redirect, 'switch-account')
  } catch (error) {
    switching.value = false
    props.page.report(error)
  }
}
async function sendEmail() {
  try {
    await api('/auth/local/email', { method: 'POST', csrf: props.data.csrf })
    notify('success', msg('login.codeSent'))
  } catch (error) {
    props.page.report(error)
  }
}
function secondFactor(methods: string[]) {
  form.show(
    msg('login.verify'),
    [
      {
        key: 'method',
        label: 'login.method',
        options: methods.map((value) => ({ value, label: msg(`login.${value}`) })),
      },
      { key: 'code', label: 'login.code', required: true, autocomplete: 'one-time-code' },
    ],
    { method: methods[0], code: '' },
    async () => {
      const result = (await api('/auth/local/verify', {
        method: 'POST',
        body: form.values,
        csrf: props.data.csrf,
      })) as { redirect: string }
      form.keepOpen = false
      navigateDocument(result.redirect, 'authentication')
    },
  )
  form.keepOpen = true
  form.info = msg('login.verifyHelp')
  if (methods.includes('email')) {
    form.secondaryLabel = msg('login.sendEmail')
    form.secondaryAction = sendEmail
  }
}
function open(register: boolean) {
  const fields = [
    ...(register ? [{ key: 'name', label: 'common.name', required: true }] : []),
    { key: 'email', label: 'users.email', required: true, email: true },
    { key: 'password', label: 'login.password', required: true, password: true },
  ]
  form.show(
    msg(register ? 'login.register' : 'login.passwordLogin'),
    fields,
    { email: '', password: '', name: '' },
    async () => {
      const result = (await api('/auth/local/password', {
        method: 'POST',
        body: { ...form.values, register },
        csrf: props.data.csrf,
      })) as { methods: string[] }
      secondFactor(result.methods)
    },
  )
  form.info = msg('login.passwordHelp')
}
</script>
<template>
  <AuthCard
    :eyebrow="msg('app.name')"
    :logo-src="brandIcon.src"
    :logo-srcset="brandIcon.srcset"
    :title="msg('login.title')"
    :subtitle="msg('login.description')"
  >
    <template v-if="hasAccounts" #body>
      <h3 class="account-list-heading">{{ msg('accounts.choose') }}</h3>
      <ul class="account-list">
        <li v-for="account in data.accounts" :key="account.id">
          <Button
            block
            align="start"
            variant="secondary"
            :disabled="switching"
            @click="selectAccount(account.id)"
          >
            <AccountIdentity :account="account" :active-label="activeLabel(account.active)" />
          </Button>
        </li>
      </ul>
      <p v-if="hasLoginOptions" class="auth-divider">{{ msg('accounts.other') }}</p>
    </template>
    <Button
      v-if="data.oauthEnabled"
      :href="oauthHref"
      variant="primary"
      block
      :disabled="switching"
    >
      {{ oauthLabel }}
    </Button>
    <template v-if="data.localLogin">
      <p v-if="data.oauthEnabled" class="auth-divider">{{ msg('login.or') }}</p>
      <Button @click="open(false)" :variant="passwordVariant" block :disabled="switching">
        {{ msg('login.passwordLogin') }}
      </Button>
    </template>
    <template v-if="canRegister" #footer>
      <div class="auth-foot-row">
        <span class="auth-foot-text">{{ msg('login.noAccount') }}</span>
        <Button @click="open(true)" variant="ghost" size="sm" :disabled="switching">
          {{ msg('login.register') }}
        </Button>
      </div>
    </template>
  </AuthCard>
  <DialogPanel v-if="form.open" :form="form" :msg="msg" />
</template>
