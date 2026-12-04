<script setup lang="ts">
import Icon from '@oxeu/center-common/ui/Icon.vue'
import { computed, ref, watch } from 'vue'
import type { User } from './data.ts'

const props = defineProps<{ account: User; activeLabel?: string }>()
const avatarFailed = ref(false)
const source = computed(() => props.account.avatar_url)
const showAvatar = computed(() => Boolean(source.value) && !avatarFailed.value)
const initial = computed(() => {
  const name = props.account.name.trim() || props.account.email.trim()
  return Array.from(name)[0]?.toLocaleUpperCase()
})
watch(source, () => {
  avatarFailed.value = false
})
</script>

<template>
  <span class="account-identity">
    <span class="user-avatar" aria-hidden="true">
      <img
        v-if="showAvatar"
        class="avatar-image"
        :src="source"
        alt=""
        referrerpolicy="no-referrer"
        @error="avatarFailed = true"
      />
      <span v-else-if="initial">{{ initial }}</span>
      <Icon v-else name="user-line" />
    </span>
    <span class="account-identity-copy">
      <span class="account-identity-name">{{ account.name }}</span>
      <span class="account-identity-email">{{ account.email }}</span>
    </span>
    <span v-if="activeLabel" class="badge">{{ activeLabel }}</span>
  </span>
</template>
