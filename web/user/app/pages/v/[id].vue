<template>
  <CategoryView />
</template>

<script setup lang="ts">
import CategoryView from '~/views/web/CategoryView.vue'

definePageMeta({
  layout: 'home',
  keepalive: true,
})
</script>
