<script setup>
defineProps({ status: { type: String, required: true } })
const labels = { aman: 'Aman', segera: 'Segera', terlambat: 'Terlambat', ditugaskan: 'Ditugaskan', dikerjakan: 'Dikerjakan', selesai: 'Selesai' }
</script>

<template><span class="badge" :class="'s-' + status">{{ labels[status] ?? status }}</span></template>
