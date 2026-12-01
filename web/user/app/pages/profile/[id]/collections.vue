<template><div /></template>

<script setup lang="ts">
import { legacyProfileRedirect } from '@/utils/routeAliases'

definePageMeta({ redirect: (route) => legacyProfileRedirect(String(route.params.id), 'collections') })
</script>
