<script setup lang="ts">
import ConsentCard from '@oxeu/center-common/ui/ConsentCard.vue'
import { navigateDocument } from '@oxeu/center-common/ui/navigation.ts'
import { computed, ref } from 'vue'
import { api } from './core.ts'
import type { PageData } from './data.ts'
import type { PageContext } from './page.ts'
const props = defineProps<{ data: PageData; page: PageContext }>()
const { msg } = props.page
const authorization = props.data.authorization!
const busy = ref(false)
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
const accountLabel = computed(() => {
  const me = props.data.me
  if (!me) return ''
  if (me.name && me.email && me.name !== me.email) return `${me.name} (${me.email})`
  return me.email || me.name
})
const details = computed(() => [
  { label: msg('oauth.account'), value: accountLabel.value, mono: false },
  { label: msg('oauth.callback'), value: authorization.redirect_uri, mono: true },
])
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
  />
</template>
