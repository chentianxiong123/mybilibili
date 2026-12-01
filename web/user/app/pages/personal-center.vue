<template><div /></template>
<script lang="ts">
// 任务 1 路由对齐：/personal-center → /space/{uid}（语义合并，B 站个人空间）。
export default {
  mounted() {
    const s = this as any
    const uid = s.$store?.state?.user?.uid
    s.$router.replace(uid ? `/space/${uid}` : '/space')
  },
}
</script>
