<script setup lang="ts">
import CheckboxField from '@oxeu/center-common/ui/CheckboxField.vue'
import DropdownSelect from '@oxeu/center-common/ui/DropdownSelect.vue'
import { computed, useId } from 'vue'
import DialogActions from './DialogActions.vue'
import DialogSurface from './DialogSurface.vue'
import type { createForm } from './forms.ts'
import type { PageContext } from './page.ts'

const props = defineProps<{ form: ReturnType<typeof createForm>; msg: PageContext['msg'] }>()
const formId = useId()
const drawer = computed(() => {
  const { danger, token, image, fields } = props.form
  return !danger && !token && !image && fields.length > 0
})

function close() {
  if (!props.form.busy) props.form.open = false
}
async function upload(event: Event, key: string) {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (!file) return
  if (file.size > 512 * 1024) {
    props.form.validationError = props.msg('apps.logoLimit')
    return
  }
  props.form.busy = true
  try {
    const bytes = new Uint8Array(await file.arrayBuffer())
    let binary = ''
    for (const byte of bytes) binary += String.fromCharCode(byte)
    props.form.values[key] = btoa(binary)
  } catch {
    props.form.validationError = props.msg('apps.logoLimit')
  } finally {
    props.form.busy = false
  }
}
</script>
<template>
  <DialogSurface
    role="dialog"
    :drawer="drawer"
    :open="form.open"
    :title="form.title"
    :busy="form.busy"
    :close-label="msg('common.close')"
    :expand-label="msg('drawer.expand')"
    @close="close"
  >
    <form :id="formId" class="space-y-4" @submit.prevent="form.submit">
      <figure v-if="form.image" class="space-y-2">
        <figcaption class="field">{{ form.image.caption }}</figcaption>
        <img
          :src="form.image.src"
          :alt="form.image.alt"
          width="256"
          height="256"
          class="mx-auto h-auto max-w-full"
        />
      </figure>
      <p v-if="form.info" class="field whitespace-pre-wrap wrap-anywhere">{{ form.info }}</p>
      <template v-if="!form.token">
        <div v-for="field in form.fields" :key="field.key" class="field">
          <label v-if="!field.multiOptions" :for="`${formId}-${field.key}`">{{
            msg(field.label)
          }}</label>
          <fieldset v-if="field.multiOptions" :disabled="form.busy" class="space-y-2">
            <legend>{{ msg(field.label) }}</legend>
            <CheckboxField
              v-for="option in field.multiOptions"
              :key="option.value"
              v-model="form.choices[field.key]"
              :value="option.value"
              :label="option.label"
              :disabled="form.busy"
            />
          </fieldset>
          <DropdownSelect
            v-else-if="field.options"
            :id="`${formId}-${field.key}`"
            v-model="form.values[field.key]"
            :label="msg(field.label)"
            :options="field.options"
            :required="field.required"
            :disabled="form.busy"
          />
          <textarea
            v-else-if="field.multiline"
            :id="`${formId}-${field.key}`"
            v-model="form.values[field.key]"
            class="input"
            :required="field.required"
            :disabled="form.busy"
          ></textarea>
          <input
            v-else-if="field.datetime"
            :id="`${formId}-${field.key}`"
            v-model="form.values[field.key]"
            type="datetime-local"
            class="input"
            :required="field.required"
            :disabled="form.busy"
          />
          <input
            v-else-if="field.password"
            :id="`${formId}-${field.key}`"
            v-model="form.values[field.key]"
            type="password"
            :autocomplete="field.autocomplete || 'current-password'"
            class="input"
            :required="field.required"
            :disabled="form.busy"
          />
          <input
            v-else-if="field.email"
            :id="`${formId}-${field.key}`"
            v-model="form.values[field.key]"
            type="email"
            autocomplete="email"
            class="input"
            :required="field.required"
            :disabled="form.busy"
          />
          <input
            v-else-if="field.file"
            :id="`${formId}-${field.key}`"
            type="file"
            accept="image/png,image/jpeg,image/webp,image/svg+xml"
            class="input"
            :required="field.required"
            :disabled="form.busy"
            @change="upload($event, field.key)"
            @cancel.stop
          />
          <input
            v-else
            :id="`${formId}-${field.key}`"
            v-model="form.values[field.key]"
            :autocomplete="field.autocomplete"
            class="input"
            :required="field.required"
            :disabled="form.busy"
          />
        </div>
      </template>
      <p v-if="form.token" class="field">
        {{ msg('apps.secretOnce') }}
        <code class="rounded-md bg-muted p-3 whitespace-pre-wrap wrap-anywhere text-foreground">{{
          form.token
        }}</code>
      </p>
      <p v-if="form.validationError" class="field">{{ form.validationError }}</p>
    </form>
    <template #actions>
      <DialogActions :form="form" :form-id="formId" :msg="msg" @close="close" />
    </template>
  </DialogSurface>
</template>
