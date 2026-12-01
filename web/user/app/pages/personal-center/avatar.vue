<template><div /></template>

<script setup lang="ts">
import { legacyPersonalCenterRedirect } from '@/utils/routeAliases'

definePageMeta({ redirect: () => legacyPersonalCenterRedirect('avatar') })
</script>
