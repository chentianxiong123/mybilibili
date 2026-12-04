<script setup lang="ts">
import CategoryView from '@/views/web/CategoryView.vue'

defineProps<{ categoryId: number }>()
</script>

<template>
  <CategoryView :category-id="categoryId" />
</template>
