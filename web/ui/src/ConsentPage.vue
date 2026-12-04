<script setup lang="ts">
import Button from '@oxeu/center-common/ui/Button.vue'
import ConsentCard from '@oxeu/center-common/ui/ConsentCard.vue'
import DropdownMenu from '@oxeu/center-common/ui/DropdownMenu.vue'
import { navigateDocument } from '@oxeu/center-common/ui/navigation.ts'
import { computed, nextTick, ref } from 'vue'
import AccountIdentity from './AccountIdentity.vue'
import { api, switchAccount } from './core.ts'
import type { PageData } from './data.ts'
import type { PageContext } from './page.ts'
const props = defineProps<{ data: PageData; page: PageContext }>()
const { msg } = props.page
const authorization = props.data.authorization!
const busy = ref(false)
const accountMenu = ref<InstanceType<typeof DropdownMenu> | null>(null)
const brandIcon = {
  src: '/static/brand/icon-32.webp',
  srcset: '/static/brand/icon-64.webp 2x, /static/brand/icon-128.webp 4x',
}
const logo = computed(() =>
  authorization.client.has_logo
    ? `/applications/${encodeURIComponent(authorization.client.id)}/logo`
    : '',
)
const scopes = computed(() => authorization.scopes.map((scope) => msg(`oauth.scope.${scope}`)))
const otherAccounts = computed(
  () => props.data.accounts?.filter((account) => !account.active) ?? [],
)
const hasOthers = computed(() => otherAccounts.value.length > 0)
const details = computed(() => [
  { label: msg('oauth.callback'), value: authorization.redirect_uri, mono: true },
])
async function selectAccount(userID: number) {
  if (busy.value) return
  busy.value = true
  try {
    const returnTo = '/oauth/authorize?request=' + encodeURIComponent(authorization.id)
    const result = await switchAccount(userID, props.data.csrf, returnTo)
    navigateDocument(result.redirect, 'switch-account')
  } catch (error) {
    busy.value = false
    props.page.report(error)
    await nextTick()
    accountMenu.value?.focus()
  }
}
async function decide(approve: boolean) {
  if (busy.value) return
  busy.value = true
  try {
    const result = (await api('/oauth/authorize', {
      method: 'POST',
      csrf: props.data.csrf,
      body: { request: authorization.id, approve },
    })) as { redirect: string }
    navigateDocument(result.redirect, 'oauth-consent')
  } catch (error) {
    props.page.report(error)
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <ConsentCard
    :eyebrow="msg('oauth.consent')"
    :brand-logo-src="brandIcon.src"
    :brand-logo-srcset="brandIcon.srcset"
    :title="authorization.client.name"
    :subtitle="authorization.client.homepage"
    :description="msg('oauth.requestAccess')"
    :logo-src="logo"
    :scopes="scopes"
    :details="details"
    :allow-label="msg('oauth.allow')"
    :deny-label="msg('oauth.deny')"
    :busy="busy"
    deny-first
    @allow="decide(true)"
    @deny="decide(false)"
  >
    <template v-if="data.me" #body>
      <div class="consent-account">
        <div class="consent-account-profile">
          <p class="consent-meta-label">{{ msg('oauth.account') }}</p>
          <AccountIdentity :account="data.me" />
        </div>
        <DropdownMenu ref="accountMenu" :label="msg('accounts.switch')" :disabled="busy">
          <div class="consent-account-menu">
            <Button
              v-for="account in otherAccounts"
              :key="account.id"
              variant="ghost"
              block
              align="start"
              :disabled="busy"
              @click="selectAccount(account.id)"
            >
              <AccountIdentity :account="account" />
            </Button>
            <div :class="{ 'consent-account-menu-add': hasOthers }">
              <Button href="/login?add=1" variant="ghost" block align="start" :disabled="busy">
                {{ msg('accounts.other') }}
              </Button>
            </div>
          </div>
        </DropdownMenu>
      </div>
    </template>
  </ConsentCard>
</template>
