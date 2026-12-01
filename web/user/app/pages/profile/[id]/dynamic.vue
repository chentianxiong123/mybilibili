<template>
  <UserProfileView />
</template>

<script setup lang="ts">
import UserProfileView from '~/views/web/UserProfileView.vue'
definePageMeta({ layout: 'simple', redirect: () => '/dynamic' })
</script>
