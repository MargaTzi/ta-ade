<script setup>
import { computed } from 'vue'
const props = defineProps({ name: { type: String, default: '' } })
const initials = computed(() => props.name.trim().split(/\s+/).slice(0, 2).map((w) => w[0]).join('').toUpperCase())
</script>

<template><span class="avatar" aria-hidden="true">{{ initials }}</span></template>
