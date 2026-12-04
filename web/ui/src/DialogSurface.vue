<script setup lang="ts">
import ModalDialog from '@oxeu/center-common/ui/ModalDialog.vue'
import SideDrawer from '@oxeu/center-common/ui/SideDrawer.vue'

const props = defineProps<{
  drawer: boolean
  open: boolean
  busy: boolean
  title: string
  closeLabel: string
  expandLabel: string
}>()
const emit = defineEmits<{ close: [] }>()
</script>

<template>
  <SideDrawer
    v-if="drawer"
    :open="props.open"
    :busy="busy"
    :title="title"
    :close-label="closeLabel"
    :expand-label="expandLabel"
    @close="emit('close')"
  >
    <slot />
    <template #footer><slot name="actions" /></template>
  </SideDrawer>
  <ModalDialog
    v-else
    :open="props.open"
    :busy="busy"
    :title="title"
    :close-label="closeLabel"
    @close="emit('close')"
  >
    <slot />
    <slot name="actions" />
  </ModalDialog>
</template>
