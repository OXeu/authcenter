<script setup lang="ts">
import ToastViewport from '@oxeu/center-common/ui/ToastViewport.vue'
import { computed, defineAsyncComponent, onMounted, watch } from 'vue'
import LoginPanel from './LoginPanel.vue'
import ConsentPage from './ConsentPage.vue'
import AccountPage from './AccountPage.vue'
import PageHeader from './PageHeader.vue'
import { createPage } from './page.ts'
import { useTheme } from './theme.ts'
import { mountToasts, notify, setToastTheme } from './toast.ts'

const WorkspacePage = defineAsyncComponent(() => import('./WorkspacePage.vue'))
const KeysPage = defineAsyncComponent(() => import('./KeysPage.vue'))
const SettingsPage = defineAsyncComponent(() => import('./SettingsPage.vue'))

const props = defineProps({ data: { type: Object, required: true } })
const data = props.data as import('./data.ts').PageData
const { theme, toggleTheme } = useTheme()
watch(theme, (value) => setToastTheme(value))
const isWorkspace = computed(() => ['applications', 'users'].includes(data.page))
const page = createPage(data)
const { msg } = page
const title = computed(
  () => data.project?.name ?? msg(data.page === 'login' ? 'login.title' : data.title),
)
onMounted(() => {
  mountToasts(data.lang, data.nonce, theme.value)
  if (data.flash) notify(data.flash.level, data.flash.message)
  if (data.page === 'login' && !data.oauthEnabled && !data.localLogin)
    notify('info', msg('login.notConfigured'))
})
</script>
<template>
  <div :data-theme="theme" class="bg-background text-foreground">
    <ToastViewport />
    <PageHeader :data="data" :msg="msg" :title="title" :theme="theme" @toggle-theme="toggleTheme">
      <LoginPanel v-if="data.page === 'login'" :data="data" :page="page" />
      <ConsentPage v-if="data.page === 'consent'" :data="data" :page="page" />
      <AccountPage v-if="data.page === 'account'" :data="data" :page="page" />
      <KeysPage v-if="data.page === 'keys'" :page="page" />
      <SettingsPage v-if="data.page === 'settings'" :page="page" />
      <WorkspacePage v-if="isWorkspace" :data="data" :page="page" :title="title" />
    </PageHeader>
  </div>
</template>
