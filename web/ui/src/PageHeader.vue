<script setup lang="ts">
import Button from '@oxeu/center-common/ui/Button.vue'
import DropdownMenu from '@oxeu/center-common/ui/DropdownMenu.vue'
import Icon from '@oxeu/center-common/ui/Icon.vue'
import NavigationLink from '@oxeu/center-common/ui/NavigationLink.vue'
import WorkspaceShell from '@oxeu/center-common/ui/WorkspaceShell.vue'
import { navigateDocument } from '@oxeu/center-common/ui/navigation.ts'
import { computed, nextTick, ref, watch } from 'vue'
import AccountIdentity from './AccountIdentity.vue'
import DangerActionButton from './DangerActionButton.vue'
import DialogPanel from './DialogPanel.vue'
import { api, switchAccount } from './core.ts'
import { dangerAction } from './danger.ts'
import { createForm } from './forms.ts'
import { createPage, type PageContext } from './page.ts'
import type { PageData } from './data.ts'
import type { Theme } from './theme.ts'

const props = defineProps<{
  data: PageData
  msg: PageContext['msg']
  title: string
  theme: Theme
}>()
const emit = defineEmits<{ 'toggle-theme': [] }>()
const { data, msg } = props
const mode = computed(() => {
  if (data.page === 'docs') return 'docs'
  if (data.page === 'login' || data.page === 'consent') return 'auth'
  return 'workspace'
})
const brandIcon = {
  src: '/static/brand/icon-32.webp',
  srcset: '/static/brand/icon-64.webp 2x, /static/brand/icon-128.webp 4x',
}
const themeLabel = computed(() => msg(props.theme === 'dark' ? 'theme.toLight' : 'theme.toDark'))
const themeIcon = computed(() => (props.theme === 'dark' ? 'moon-line' : 'sun-line'))
const docsPages = [
  { page: 'index', href: '/docs/', label: 'docs.overview', icon: 'book-open-line' },
  { page: 'api', href: '/docs/api', label: 'docs.api', icon: 'code-s-slash-line' },
  { page: 'mcp', href: '/docs/mcp', label: 'docs.mcp', icon: 'plug-line' },
  {
    page: 'configuration',
    href: '/docs/configuration',
    label: 'docs.configuration',
    icon: 'equalizer-line',
  },
  { page: 'security', href: '/docs/security', label: 'docs.security', icon: 'shield-line' },
]
const currentDoc = computed(() => data.docPage ?? 'index')
const secondaryLinks = computed(() =>
  mode.value === 'docs'
    ? docsPages.map(({ href, label, icon, page }) => ({
        href,
        label: msg(label),
        icon,
        current: page === currentDoc.value,
      }))
    : [],
)
const links = computed(() => {
  const applications = {
    href: '/applications',
    label: msg('title.applications'),
    icon: 'apps-2-line',
    current: data.page === 'applications',
  }
  return [
    ...(data.loggedIn ? [applications] : []),
    ...(data.isAdmin
      ? [
          {
            href: '/users',
            label: msg('nav.users'),
            icon: 'group-line',
            current: data.page === 'users',
          },
        ]
      : []),
    {
      href: '/docs/',
      label: msg('nav.docs'),
      icon: 'book-open-line',
      current: mode.value === 'docs',
    },
  ]
})

const avatarFailed = ref(false)
const avatarSource = computed(() => data.me?.avatar_url ?? '')
const showAvatar = computed(() => Boolean(avatarSource.value) && !avatarFailed.value)
watch(avatarSource, () => {
  avatarFailed.value = false
})
const avatarInitial = computed(() => {
  const name = data.me?.name.trim() || data.me?.email || ''
  return Array.from(name)[0]?.toLocaleUpperCase() ?? ''
})
const roleLabel = computed(() => (data.me ? msg(`role.${data.me.role}`) : ''))
const identityLabel = computed(() => `${data.me?.name ?? ''} ${roleLabel.value}`)
const showAccount = computed(() => mode.value !== 'auth' && data.loggedIn && Boolean(data.me))
const page = createPage(data)
const form = createForm(page)
const switching = ref(false)
const otherAccounts = computed(() => data.accounts?.filter((account) => !account.active) ?? [])
const userMenu = ref<InstanceType<typeof DropdownMenu> | null>(null)
const signOutAction = computed(() =>
  dangerAction(form, 'signOut', msg('nav.signOut'), data.me?.name ?? '', logout),
)
watch(
  () => form.open,
  async (open) => {
    if (!open) {
      await nextTick()
      userMenu.value?.focus()
    }
  },
)
async function logout(): Promise<void> {
  await api('/logout', { method: 'POST', csrf: data.csrf })
  navigateDocument('/login', 'sign-out')
}
async function selectAccount(userID: number) {
  if (switching.value) return
  switching.value = true
  try {
    const result = await switchAccount(userID, data.csrf)
    navigateDocument(result.redirect, 'switch-account')
  } catch (error) {
    switching.value = false
    page.report(error)
    await nextTick()
    userMenu.value?.focus()
  }
}
</script>

<template>
  <NavigationLink class="skip-link" href="#main">{{ msg('nav.skip') }}</NavigationLink>
  <WorkspaceShell
    :mode="mode"
    :links="links"
    :nav-label="msg('nav.main')"
    :secondary-links="secondaryLinks"
    :secondary-nav-label="msg('docs.navigation')"
    :secondary-title="msg('nav.docs')"
    sidebar-storage-key="ac_sidebar_collapsed"
    :collapse-label="msg('nav.collapseSidebar')"
    :expand-label="msg('nav.expandSidebar')"
  >
    <template #brand>
      <NavigationLink class="workspace-brand-link" href="/applications">
        <img
          :src="brandIcon.src"
          :srcset="brandIcon.srcset"
          width="32"
          height="32"
          class="brand-image"
          alt=""
        />
        <span>{{ msg('app.name') }}</span>
      </NavigationLink>
    </template>
    <template #utilities>
      <Button
        type="button"
        :aria-label="themeLabel"
        @click="emit('toggle-theme')"
        variant="ghost"
        content="icon"
        :icon="themeIcon"
      />
      <DropdownMenu :label="data.languageLabel" compact>
        <template #trigger><Icon name="global-line" /></template>
        <Button
          v-for="language in data.languages"
          :key="language.tag"
          :href="`/language?lang=${language.tag}`"
          :aria-current="language.tag === data.lang ? 'true' : undefined"
          variant="ghost"
          block
          align="start"
        >
          {{ language.label }}
        </Button>
      </DropdownMenu>
    </template>
    <template v-if="showAccount && data.me" #account>
      <DropdownMenu
        ref="userMenu"
        :label="identityLabel"
        :disabled="switching"
        block
        :trigger-label="data.me.name"
      >
        <template #trigger>
          <div class="user-avatar" role="img" :aria-label="identityLabel">
            <img
              v-if="showAvatar"
              :src="avatarSource"
              class="avatar-image"
              alt=""
              referrerpolicy="no-referrer"
              @error="avatarFailed = true"
            />
            <span v-else-if="avatarInitial" aria-hidden="true">{{ avatarInitial }}</span>
            <Icon v-else name="user-line" />
          </div>
        </template>
        <div class="account-menu">
          <div class="account-menu-profile">
            <div class="user-avatar account-menu-avatar" role="img" :aria-label="identityLabel">
              <img
                v-if="showAvatar"
                :src="avatarSource"
                class="avatar-image"
                alt=""
                referrerpolicy="no-referrer"
                @error="avatarFailed = true"
              />
              <span v-else-if="avatarInitial" aria-hidden="true">{{ avatarInitial }}</span>
              <Icon v-else name="user-line" />
            </div>
            <div class="account-menu-identity">
              <p class="account-menu-name">{{ data.me.name }}</p>
              <p class="account-menu-email">{{ data.me.email }}</p>
              <p class="account-menu-role">{{ roleLabel }}</p>
            </div>
          </div>
          <div class="account-menu-links">
            <Button
              href="/account"
              :aria-current="data.page === 'account' ? 'page' : undefined"
              :data-active="data.page === 'account'"
              variant="ghost"
              block
              align="start"
              content="icon-text"
              icon="shield-user-line"
            >
              {{ msg('nav.account') }}
            </Button>
            <Button
              href="/keys"
              :aria-current="data.page === 'keys' ? 'page' : undefined"
              :data-active="data.page === 'keys'"
              variant="ghost"
              block
              align="start"
              content="icon-text"
              icon="key-line"
            >
              {{ msg('nav.keys') }}
            </Button>
            <Button
              v-if="data.isAdmin"
              href="/users"
              :aria-current="data.page === 'users' ? 'page' : undefined"
              :data-active="data.page === 'users'"
              variant="ghost"
              block
              align="start"
              content="icon-text"
              icon="group-line"
            >
              {{ msg('nav.users') }}
            </Button>
            <Button
              v-if="data.isAdmin"
              href="/settings"
              :aria-current="data.page === 'settings' ? 'page' : undefined"
              :data-active="data.page === 'settings'"
              variant="ghost"
              block
              align="start"
              content="icon-text"
              icon="settings-3-line"
            >
              {{ msg('nav.settings') }}
            </Button>
          </div>
          <div class="account-menu-switcher">
            <p v-if="otherAccounts.length" class="account-menu-section-label">
              {{ msg('accounts.switch') }}
            </p>
            <Button
              v-for="account in otherAccounts"
              :key="account.id"
              variant="ghost"
              block
              align="start"
              :disabled="switching"
              @click="selectAccount(account.id)"
            >
              <AccountIdentity :account="account" />
            </Button>
            <Button href="/login?add=1" variant="ghost" block align="start" :disabled="switching">
              {{ msg('accounts.add') }}
            </Button>
          </div>
          <div class="account-menu-sign-out">
            <DangerActionButton :action="signOutAction" :disabled="form.busy" />
          </div>
        </div>
      </DropdownMenu>
    </template>
    <template v-if="mode === 'docs'" #secondary-footer>
      <NavigationLink class="workspace-docs-link" :href="`/docs/${currentDoc}.md`">
        {{ msg('docs.raw') }}
      </NavigationLink>
    </template>
    <div v-if="mode !== 'docs'" id="main" tabindex="-1" class="page-content">
      <h1 v-if="mode === 'workspace'" class="page-heading">
        {{ title }}
      </h1>
      <slot />
    </div>
  </WorkspaceShell>
  <DialogPanel v-if="form.open" :form="form" :msg="msg" />
</template>
