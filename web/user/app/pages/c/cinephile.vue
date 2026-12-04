<script setup lang="ts">
import CategoryLandingView from '@/components/channels/CategoryLandingView.vue'

definePageMeta({ layout: 'home', keepalive: true })
useHead({ title: '影视 - mybilibili' })
</script>

<template>
  <CategoryLandingView :category-id="181" />
</template>
