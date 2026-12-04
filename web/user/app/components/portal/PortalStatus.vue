<script setup lang="ts">
defineProps<{ loading: boolean; error: string; empty: boolean; message: string }>()
defineEmits<{ retry: [] }>()
</script>

<template>
  <div v-if="loading || error || empty" class="portal-status" :role="error ? 'alert' : 'status'" aria-live="polite">
    <span class="status-symbol" aria-hidden="true">{{ loading ? '···' : error ? '!' : '⌑' }}</span>
    <p>{{ loading ? '加载中…' : error || message }}</p>
    <button v-if="error" type="button" @click="$emit('retry')">重新加载</button>
  </div>
</template>

<style scoped>
.portal-status { min-height: 180px; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 12px; color: #9499a0; font-size: 14px; }
.status-symbol { font-size: 44px; color: #c9cdd2; line-height: 1; }
button { border: 1px solid #00aeec; border-radius: 6px; padding: 8px 22px; background: #fff; color: #00aeec; cursor: pointer; }
</style>
