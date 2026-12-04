<script setup lang="ts">
import type { PortalEntry } from '@/api/portal'
defineProps<{ entry: PortalEntry | null }>()
defineEmits<{ close: [] }>()
</script>

<template>
  <el-dialog :model-value="!!entry" :title="entry?.title" width="min(720px, 92vw)" append-to-body @update:model-value="!$event && $emit('close')">
    <template v-if="entry">
      <p class="detail-category">{{ entry.category }}</p>
      <p class="detail-summary">{{ entry.summary }}</p>
      <div class="detail-content">{{ entry.content || '暂无更多说明' }}</div>
      <slot />
    </template>
  </el-dialog>
</template>

<style scoped>
.detail-category { color: #00aeec; margin-bottom: 12px; }
.detail-summary { color: #61666d; margin-bottom: 18px; }
.detail-content { white-space: pre-wrap; overflow-wrap: anywhere; line-height: 1.9; color: #18191c; margin-bottom: 24px; max-height: 52vh; overflow-y: auto; }
</style>
