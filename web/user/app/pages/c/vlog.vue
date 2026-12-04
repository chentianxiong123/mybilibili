<script setup lang="ts">
import CategoryLandingView from '@/components/channels/CategoryLandingView.vue'
import { categorySlugIds } from '@/utils/categoryRoutes'

definePageMeta({ layout: 'home', keepalive: true })
useHead({ title: 'VLOG - mybilibili' })
</script>

<template>
  <CategoryLandingView :category-id="categorySlugIds.vlog" />
</template>
