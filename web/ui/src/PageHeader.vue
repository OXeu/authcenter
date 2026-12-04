<script setup lang="ts">
import Button from '@oxeu/center-common/ui/Button.vue'
import DropdownMenu from '@oxeu/center-common/ui/DropdownMenu.vue'
import NavigationLink from '@oxeu/center-common/ui/NavigationLink.vue'
import WorkspaceShell from '@oxeu/center-common/ui/WorkspaceShell.vue'
import { navigateDocument } from '@oxeu/center-common/ui/navigation.ts'
import { computed, nextTick, ref, watch } from 'vue'
import DangerActionButton from './DangerActionButton.vue'
import DialogPanel from './DialogPanel.vue'
import { api } from './core.ts'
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
const themeIcon = computed(() => (props.theme === 'dark' ? 'ri-moon-line' : 'ri-sun-line'))
const navLabel = computed(() => msg(mode.value === 'docs' ? 'docs.navigation' : 'nav.main'))
const docsPages = [
  { page: 'index', href: '/docs/', label: 'docs.overview', icon: 'ri-book-open-line' },
  { page: 'api', href: '/docs/api', label: 'docs.api', icon: 'ri-code-s-slash-line' },
  { page: 'mcp', href: '/docs/mcp', label: 'docs.mcp', icon: 'ri-plug-line' },
  {
    page: 'configuration',
    href: '/docs/configuration',
    label: 'docs.configuration',
    icon: 'ri-equalizer-line',
  },
  { page: 'security', href: '/docs/security', label: 'docs.security', icon: 'ri-shield-line' },
]
const links = computed(() => {
  const applications = {
    href: '/applications',
    label: msg('title.applications'),
    icon: 'ri-apps-2-line',
    current: data.page === 'applications',
  }
  if (mode.value === 'docs') {
    const current = data.docPage ?? 'index'
    return [
      ...(data.loggedIn ? [applications] : []),
      ...docsPages.map(({ href, label, icon, page }) => ({
        href,
        label: msg(label),
        icon,
        current: page === current,
      })),
      { href: `/docs/${current}.md`, label: msg('docs.raw'), icon: 'ri-file-text-line' },
    ]
  }
  return [
    applications,
    ...(data.isAdmin
      ? [
          {
            href: '/users',
            label: msg('nav.users'),
            icon: 'ri-group-line',
            current: data.page === 'users',
          },
        ]
      : []),
    { href: '/docs/', label: msg('nav.docs'), icon: 'ri-book-open-line' },
  ]
})

const avatarFailed = ref(false)
const avatarSource = computed(() => data.me?.avatar_url ?? '')
const showAvatar = computed(() => Boolean(avatarSource.value) && !avatarFailed.value)
watch(avatarSource, () => {
  avatarFailed.value = false
})
const roleIcon = computed(() => (data.me?.role === 'admin' ? 'ri-vip-crown-line' : 'ri-eye-line'))
const avatarInitial = computed(() => {
  const name = data.me?.name.trim() || data.me?.email || ''
  return Array.from(name)[0]?.toLocaleUpperCase() ?? ''
})
const roleLabel = computed(() => (data.me ? msg(`role.${data.me.role}`) : ''))
const identityLabel = computed(() => `${data.me?.name ?? ''} ${roleLabel.value}`)
const showAccount = computed(() => mode.value !== 'auth' && data.loggedIn && Boolean(data.me))
const form = createForm(createPage(data))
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
</script>

<template>
  <NavigationLink class="sr-only focus:not-sr-only" href="#main">{{
    msg('nav.skip')
  }}</NavigationLink>
  <WorkspaceShell
    :mode="mode"
    :links="links"
    :nav-label="navLabel"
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
          class="shrink-0 rounded-md"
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
        <template #trigger><i class="ri-global-line" aria-hidden="true"></i></template>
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
      <DropdownMenu ref="userMenu" :label="identityLabel" compact>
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
            <i v-else class="ri-user-line" aria-hidden="true"></i>
          </div>
        </template>
        <div class="w-56 max-w-full">
          <div class="flex items-center gap-3 px-2.5 py-2">
            <div class="user-avatar h-10 w-10" role="img" :aria-label="identityLabel">
              <img
                v-if="showAvatar"
                :src="avatarSource"
                class="avatar-image"
                alt=""
                referrerpolicy="no-referrer"
                @error="avatarFailed = true"
              />
              <span v-else-if="avatarInitial" aria-hidden="true">{{ avatarInitial }}</span>
              <i v-else class="ri-user-line" aria-hidden="true"></i>
            </div>
            <div class="min-w-0 space-y-1">
              <p class="break-words font-semibold">{{ data.me.name }}</p>
              <div class="flex items-center gap-1.5">
                <span class="badge role-badge" :data-role="data.me.role" aria-hidden="true">
                  <i :class="roleIcon" aria-hidden="true"></i>
                </span>
                <p class="text-xs text-muted-foreground">{{ roleLabel }}</p>
              </div>
            </div>
          </div>
          <div class="border-t border-divider py-1">
            <Button
              href="/account"
              :aria-current="data.page === 'account' ? 'page' : undefined"
              :data-active="data.page === 'account'"
              variant="ghost"
              block
              align="start"
              content="icon-text"
              icon="ri-shield-user-line"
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
              icon="ri-key-line"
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
              icon="ri-group-line"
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
              icon="ri-settings-3-line"
            >
              {{ msg('nav.settings') }}
            </Button>
          </div>
          <div class="border-t border-divider pt-1">
            <DangerActionButton :action="signOutAction" :disabled="form.busy" />
          </div>
        </div>
      </DropdownMenu>
    </template>
    <div v-if="mode !== 'docs'" id="main" tabindex="-1" class="grid w-full min-w-0 gap-3.5">
      <h1 v-if="mode === 'workspace'" class="break-words text-xl font-semibold tracking-tight">
        {{ title }}
      </h1>
      <slot />
    </div>
  </WorkspaceShell>
  <DialogPanel v-if="form.open" :form="form" :msg="msg" />
</template>
