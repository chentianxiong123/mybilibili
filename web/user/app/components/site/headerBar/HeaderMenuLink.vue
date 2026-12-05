<script setup lang="ts">
import { ref } from 'vue'
import VPopover from '../popover/VPopover.vue'
import HeaderNavPanel from './HeaderNavPanel.vue'
defineProps<{ kind: 'game' | 'manga' | 'match' | 'activity' | 'download'; href: string; label: string }>()
const opened = ref(false)
</script>
<template>
  <VPopover class="header-menu-link" :gap="0" pop-style="padding-top: 8px;" @show="opened = true">
    <template #reference><a :href="href" target="_blank" rel="noopener" class="menu-trigger" :class="kind + '-trigger'"><i v-if="kind === 'download'" class="iconfont icon-xiazai" aria-hidden="true" /><span>{{ label }}</span></a></template>
    <template #content><HeaderNavPanel v-if="opened" :kind="kind" /></template>
  </VPopover>
</template>
<style scoped>
.header-menu-link { flex-shrink: 0; margin-right: var(--header-link-gap, 20px); }
.header-menu-link:has(.download-trigger) { margin-right: 0; }
.menu-trigger { display: flex; align-items: center; gap: 4px; height: 64px; margin-right: 0; color: inherit; text-decoration: none; font-size: inherit; line-height: normal; cursor: pointer; }
.menu-trigger:focus-visible { outline: 2px solid #00aeec; outline-offset: -4px; }
.download-trigger { margin-right: 0; }
.download-trigger .iconfont { width: 16px; font-size: 16px; }
@media (max-width: 1366.9px) { .header-menu-link:has(.activity-trigger) { display: none; } }
.activity-trigger { width: 54px; justify-content: center; color: #fff; font-size: 16px; font-weight: 700; letter-spacing: 2px; text-shadow: -1px -1px #9f6aff, 1px 1px #9f6aff, -1px 1px #9f6aff, 1px -1px #9f6aff, 0 0 6px #7a43ec; }
.menu-trigger:hover span { animation: nav-jump .3s; }
@keyframes nav-jump { 50% { transform: translateY(-4px); } }
@media (prefers-reduced-motion: reduce) { .menu-trigger:hover span { animation: none; } }
</style>
