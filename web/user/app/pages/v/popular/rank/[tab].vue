<template>
  <main class="route-placeholder">
    <h1>排行榜</h1>
    <p>排行榜页面将按本站可用数据展示。</p>
    <a href="/v/popular/all">返回热门</a>
  </main>
</template>

<script setup lang="ts">
useHead({ title: '排行榜 - mybilibili' })
</script>

<style scoped>
.route-placeholder { max-width: 1200px; margin: 64px auto; padding: 32px; color: #18191c; }
.route-placeholder h1 { margin: 0 0 16px; font-size: 24px; }
.route-placeholder p { color: #61666d; }
</style>
