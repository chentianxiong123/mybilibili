<template>
  <UserProfileView />
</template>

<script setup lang="ts">
import UserProfileView from '~/views/web/UserProfileView.vue'
definePageMeta({ layout: 'simple', redirect: (route) => '/space/' + route.params.id + '/collections' })
</script>
