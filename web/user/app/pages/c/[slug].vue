<script setup lang="ts">
import CategoryLandingView from '@/components/channels/CategoryLandingView.vue'
import { categorySlugIds, categorySlugNames } from '@/utils/categoryRoutes'

definePageMeta({ layout: 'home', keepalive: true })

const route = useRoute()
const slug = String(route.params.slug ?? '') as keyof typeof categorySlugIds
const categoryId = categorySlugIds[slug]

if (categoryId === undefined) {
  throw createError({ statusCode: 404, statusMessage: '未知频道' })
}

useHead({ title: (categorySlugNames[slug] || slug) + ' - mybilibili' })
</script>

<template>
  <CategoryLandingView :category-id="categoryId" />
</template>
