<script setup>
import { onMounted, ref } from 'vue'

defineProps({ title: String, error: String, saving: Boolean, submitLabel: { type: String, default: 'Simpan' }, danger: Boolean, hideCancel: Boolean })
const emit = defineEmits(['submit', 'close'])
const dialog = ref()
onMounted(() => dialog.value.showModal())
</script>

<template>
  <dialog ref="dialog" :aria-label="title" @cancel.prevent="emit('close')">
    <form @submit.prevent="emit('submit')">
      <h2>{{ title }}</h2>
      <slot />
      <p v-if="error" class="error" role="alert">{{ error }}</p>
      <div class="actions">
        <button v-if="!hideCancel" type="button" @click="emit('close')">Batal</button>
        <button :class="danger ? 'danger' : 'primary'" :disabled="saving">{{ saving ? 'Memproses…' : submitLabel }}</button>
      </div>
    </form>
  </dialog>
</template>
