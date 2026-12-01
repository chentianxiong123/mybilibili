<script setup lang="ts">
// /user/[id] 与 /profile/[id] 均已统一 redirect 到 /space/[uid]。
// 保留本组件作为历史引用，新的用户主页只维护 space 页面。
import UserProfileView from '~/views/web/UserProfileView.vue'
</script>

<template>
  <UserProfileView />
</template>
