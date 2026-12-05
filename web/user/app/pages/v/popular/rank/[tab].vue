<template><PopularView tab="rank" /></template>
<script setup lang="ts">
import PopularView from '~/views/web/PopularView.vue'
definePageMeta({ layout: 'default', validate: route => route.params.tab === 'all' })
</script>
