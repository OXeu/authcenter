<script setup lang="ts">
import Button from '@oxeu/center-common/ui/Button.vue'
import type { createForm } from './forms.ts'
import type { PageContext } from './page.ts'

defineProps<{ form: ReturnType<typeof createForm>; formId: string; msg: PageContext['msg'] }>()
const emit = defineEmits<{ close: [] }>()
</script>

<template>
  <div class="flex flex-wrap justify-end gap-2">
    <Button
      v-if="form.secondaryLabel"
      type="button"
      :disabled="form.busy"
      @click="form.secondary()"
      variant="secondary"
    >
      {{ form.secondaryLabel }}
    </Button>
    <Button type="button" :disabled="form.busy" @click="emit('close')" variant="ghost">
      {{ msg(form.token ? 'common.close' : 'common.cancel') }}
    </Button>
    <Button
      v-if="!form.token"
      :form="formId"
      :variant="form.danger ? 'danger' : 'primary'"
      type="submit"
      :disabled="form.busy"
    >
      {{ msg('confirm.ok') }}
    </Button>
  </div>
</template>
