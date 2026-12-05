<script setup lang="ts">
import { computed, onMounted } from 'vue'
import HeaderBar from '@/components/site/headerBar/HeaderBar.vue'
import { useAppStore } from '@/stores/app'
const store = useAppStore()
const state = computed(() => {
  if (!store.isLogin) return '登录后查看会员状态'
  const vip = Number((store.user as any)?.vip)
  return ({ 1: '月度大会员', 2: '季度大会员', 3: '年度大会员' } as Record<number, string>)[vip] || '暂未开通大会员'
})
onMounted(() => { if (store.isLogin) void store.getPersonalInfo() })
useHead({ title: '大会员 - mybilibili' })
</script>
<template>
  <div class="vip-center"><div class="vip-header"><HeaderBar light-background full-navigation /></div><main><div class="vip-hero"><span class="vip-mark" aria-hidden="true">✧</span><h1>大会员</h1><p>与你一起，发现更多精彩</p></div><section class="vip-status"><h2>{{ state }}</h2><p>会员开通与权益服务暂未开放</p><button v-if="!store.isLogin" @click="store.openLogin = true">立即登录</button></section></main></div>
</template>
<style scoped>
.vip-center { min-height: 100vh; background: #fff; color: #18191c; } .vip-header { height: 64px; position: relative; } .vip-hero { background: linear-gradient(120deg,#fbe3ed,#fff4e9); text-align: center; padding: 64px 24px; color: #b46478; } .vip-mark { font-size: 48px; } h1 { font-size: 40px; margin: 8px 0; } .vip-status { max-width: 1000px; margin: 40px auto; padding: 32px; border: 1px solid #e3e5e7; border-radius: 12px; } h2 { font-size: 22px; } .vip-status p { color: #9499a0; } button { border: 0; background: #fb7299; color: #fff; padding: 10px 32px; border-radius: 6px; cursor: pointer; }
</style>
