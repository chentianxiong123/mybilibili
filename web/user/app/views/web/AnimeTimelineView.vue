<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import ChannelMasthead from '@/components/channels/ChannelMasthead.vue'
import ChannelFooter from '@/components/channels/ChannelFooter.vue'
import { useAnimeChannel } from '@/composables/useAnimeChannel'
import { animeTimelineDays, animeTimelineEntries } from '@/utils/animeTimeline'

const { videos, loading, error, load } = useAnimeChannel()
const days = animeTimelineDays()
const offset = ref(5)
const activeDay = ref(days.find(day => day.today)?.key || '')
const entries = computed(() => animeTimelineEntries(videos.value))
function groups(date: string) {
  const groups = new Map<string, typeof entries.value>()
  for (const entry of entries.value.filter(item => item.date === date)) {
    const group = groups.get(entry.time) || []
    group.push(entry)
    groups.set(entry.time, group)
  }
  return [...groups].map(([time, items]) => ({ time, items }))
}
function move(direction: number) { offset.value = Math.max(0, Math.min(9, offset.value + direction)) }
function selectDay(key: string, index: number) {
  activeDay.value = key
  offset.value = Math.max(0, Math.min(9, index - 1))
}
onMounted(load)
</script>

<template>
  <div class="anime-timeline-page">
    <ChannelMasthead />
    <main class="timeline-main">
      <nav class="timeline-crumb" aria-label="番剧栏目"><a href="/anime">全部</a><a href="/anime/timeline" aria-current="page">新番时间表</a><a href="/anime/index">番剧索引</a></nav>
      <section class="timeline-container" aria-label="新番时间表" :aria-busy="loading">
        <div class="timeline-header">
          <button class="timeline-arrow arrow-left" aria-label="查看前一天" :disabled="offset === 0" @click="move(-1)"><svg viewBox="0 0 14 26" aria-hidden="true"><path d="M12 2 2 13l10 11" /></svg></button>
          <div class="timeline-week-window">
            <div class="timeline-week-track" :style="{ transform: `translateX(-${offset * 280}px)` }">
              <div v-for="(day, index) in days" :key="day.key" class="timeline-head">
                <button class="timeline-day" :class="{ today: day.today, selected: activeDay === day.key }" :aria-pressed="activeDay === day.key" :aria-label="`${day.key} ${day.week}${day.today ? ' 今天' : ''}`" @click="selectDay(day.key, index)">
                  <i class="iconfont icon-dianshi" aria-hidden="true" /><span class="timeline-date">{{ day.date }}</span><span class="timeline-week">{{ day.week }}</span><span class="timeline-indicator" />
                </button>
              </div>
            </div>
          </div>
          <button class="timeline-arrow arrow-right" aria-label="查看后一天" :disabled="offset === 9" @click="move(1)"><svg viewBox="0 0 14 26" aria-hidden="true"><path d="m2 2 10 11L2 24" /></svg></button>
        </div>
        <div v-if="error" class="timeline-request-state" role="alert"><p>{{ error }}</p><button @click="load">重新加载</button></div>
        <div v-else class="timeline-window">
          <div class="timeline-track" :style="{ transform: `translateX(-${offset * 280}px)` }">
            <section v-for="day in days" :key="day.key" class="timeline-column" :aria-label="`${day.key} ${day.week}`">
              <div class="timeline-column-content" :class="{ 'today-column': day.today }">
                <template v-if="groups(day.key).length">
                  <div v-for="group in groups(day.key)" :key="group.time" class="timeline-group">
                    <time class="timeline-group-time">{{ group.time }}</time>
                    <ul class="timeline-season-list">
                      <li v-for="(entry, index) in group.items" :key="`${entry.video.manuscriptId}-${index}`" class="timeline-season">
                        <a class="timeline-season-cover" :href="entry.video.href" :aria-label="entry.video.title"><img v-if="entry.video.coverUrl" :src="entry.video.coverUrl" :alt="entry.video.title" loading="lazy"><i v-else class="iconfont icon-dianshi" aria-hidden="true" /></a>
                        <div class="timeline-season-body"><a :href="entry.video.href" class="timeline-season-title" :title="entry.video.title">{{ entry.video.title }}</a><a class="timeline-season-info" :href="entry.video.href">{{ entry.label }}</a></div>
                      </li>
                    </ul>
                  </div>
                </template>
                <div v-else class="timeline-day-empty"><i class="iconfont icon-dianshi" aria-hidden="true" /><p>{{ loading ? '正在加载时间表' : '暂无排期' }}</p></div>
              </div>
            </section>
          </div>
        </div>
      </section>
      <p v-if="!loading && !error && !entries.length" class="timeline-notice" role="status">本站暂未发布番剧排期，可前往<a href="/anime/index">番剧索引</a>浏览已有内容。</p>
    </main>
    <ChannelFooter />
  </div>
</template>

<style scoped>
.anime-timeline-page { min-width: 1100px; min-height: 100vh; background: #fff; color: #18191c; font: 16px / normal 'Microsoft Yahei', Tahoma, Helvetica, Arial, '宋体', sans-serif; }
.anime-timeline-page a { color: inherit; text-decoration: none; }
.anime-timeline-page button { font-family: inherit; cursor: pointer; }
.timeline-main { width: 1160px; margin: 0 auto; padding-bottom: 20px; }
.timeline-crumb { height: 28px; padding-top: 5px; box-sizing: content-box; display: flex; gap: 40px; }
.timeline-crumb a { font-size: 14px; line-height: 28px; color: #61666d; }
.timeline-crumb a[aria-current='page'], .timeline-crumb a:hover { color: #00aeec; }
.timeline-container { position: relative; padding: 66px 0 20px; min-height: 600px; box-sizing: content-box; }
.timeline-header { position: absolute; inset: 0 0 auto; height: 60px; background: #fff; }
.timeline-week-window { position: relative; height: 66px; overflow: hidden; }
.timeline-week-track, .timeline-track { display: flex; width: max-content; transition: transform .2s ease; }
.timeline-head { flex: 0 0 280px; height: 66px; position: relative; }
.timeline-day { display: block; position: absolute; top: 14px; left: 33px; width: 103px; height: 52px; padding: 10px 10px 2px; border: 0; background: #fff; color: #9499a0; text-align: left; }
.timeline-day > i { display: block; width: 38px; height: 36px; font-size: 36px; line-height: 36px; color: #ccd0d4; }
.timeline-date { position: absolute; left: 48px; top: 12px; width: 40px; font-size: 12px; line-height: normal; }
.timeline-week { position: absolute; left: 48px; top: 28px; font-size: 14px; line-height: normal; }
.timeline-indicator { position: absolute; height: 3px; width: 80px; left: 50%; bottom: 0; margin-left: -40px; border-radius: 8px; background: #f1f2f3; }
.timeline-day.today { top: 1px; height: 65px; width: 125px; color: #18191c; }
.timeline-day.today > i { color: #18191c; width: 50px; height: 48px; font-size: 48px; line-height: 48px; }
.timeline-day.today .timeline-date { left: 60px; top: 16px; width: 50px; font-size: 14px; }
.timeline-day.today .timeline-week { left: 65px; top: 32px; font-size: 18px; }
.timeline-day.today .timeline-indicator { width: 102px; height: 6px; margin-left: -51px; background: #ff6699; }
.timeline-day.selected:not(.today) .timeline-indicator { background: #00aeec; }
.timeline-arrow { position: absolute; top: 38px; z-index: 1; width: 14px; height: 26px; border: 0; background: #fff; padding: 0; color: #999; }
.timeline-arrow svg { display: block; width: 14px; height: 26px; fill: none; stroke: currentColor; stroke-width: 3; stroke-linecap: round; stroke-linejoin: round; }
.timeline-arrow:disabled { opacity: .3; cursor: default; }
.arrow-left { left: 0; }.arrow-right { right: 0; }
.timeline-window { margin: 0 20px; overflow: hidden; min-height: 600px; }
.timeline-column { flex: 0 0 280px; width: 280px; min-height: 600px; }
.timeline-column-content { position: relative; left: 26px; min-height: 600px; box-sizing: border-box; border-left: 1px dashed #ccc; padding-right: 26px; }
.today-column { border-left-color: #ff6699; }
.timeline-group { position: relative; }
.timeline-group-time { position: absolute; left: 8px; top: 20px; font-size: 12px; color: #9499a0; }
.timeline-season-list { margin: 0; padding: 20px 0 0 48px; list-style: none; }
.timeline-season { position: relative; height: 72px; }
.timeline-season + .timeline-season { margin-top: 20px; }
.timeline-season-cover { position: absolute; display: flex; align-items: center; justify-content: center; width: 72px; height: 72px; border-radius: 4px; overflow: hidden; background: #f1f2f3; }
.timeline-season-cover img { width: 100%; height: 100%; object-fit: cover; }
.timeline-season-cover i { font-size: 32px; color: #c9ccd0; }
.timeline-season-body { padding-left: 80px; }
.timeline-season-title { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; max-height: 36px; overflow: hidden; font-size: 12px; line-height: 18px; }
.timeline-season-title:hover { color: #00aeec; }
.timeline-season-info { position: absolute; bottom: 0; left: 80px; max-width: calc(100% - 80px); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: #999 !important; font-size: 12px; line-height: 18px; }
.timeline-day-empty { padding: 20px 0 0 48px; font-size: 12px; color: #9499a0; }
.timeline-day-empty i { display: block; font-size: 48px; color: #e3e5e7; }
.timeline-day-empty p { margin: 8px 0; }
.timeline-notice { margin: 0; font-size: 12px; color: #9499a0; text-align: center; }
.timeline-notice a { color: #00aeec; }
.timeline-request-state { min-height: 600px; display: flex; flex-direction: column; justify-content: center; align-items: center; color: #9499a0; font-size: 14px; }
.timeline-request-state button { border: 1px solid #00aeec; border-radius: 4px; padding: 8px 20px; color: #00aeec; background: #fff; }
@media (max-width: 1399.9px) { .timeline-main { width: 980px; } .timeline-window { margin-inline: 0; } }
@media (prefers-reduced-motion: reduce) { .timeline-week-track, .timeline-track { transition: none; } }
</style>
