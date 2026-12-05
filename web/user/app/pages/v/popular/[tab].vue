<template>
  <PopularView :tab="tab" />
</template>

<script setup lang="ts">
import PopularView from '~/views/web/PopularView.vue'
const route = useRoute()
const tab = computed(() => String(route.params.tab || 'all'))
definePageMeta({ layout: 'default', validate: route => ['all', 'weekly', 'history'].includes(String(route.params.tab)) })
</script>
