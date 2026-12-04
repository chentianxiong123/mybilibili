<script setup lang="ts">
import CategoryLandingView from '@/components/channels/CategoryLandingView.vue'
import { categoryLandingIds } from '@/utils/categoryRoutes'

definePageMeta({ layout: 'home', keepalive: true })
useHead({ title: '电视剧 - mybilibili' })
</script>

<template>
  <CategoryLandingView :category-id="categoryLandingIds.tv" />
</template>
