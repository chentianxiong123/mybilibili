<script setup lang="ts">
import CategoryLandingView from '@/components/channels/CategoryLandingView.vue'

definePageMeta({ layout: 'home', keepalive: true })
useHead({ title: '电影 - mybilibili' })
</script>

<template>
  <CategoryLandingView :category-id="23" />
</template>
