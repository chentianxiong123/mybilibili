<template>
    <div class="search-video">
        <div class="search-page i_wrapper">
            <div class="container">
                <div class="video-card" v-for="(item, index) in videoList" :key="index">
                    <!-- 骨架屏 -->
                    <div class="video-card__skeleton hide">
                        <div class="video-card__skeleton--cover"></div>
                        <div class="video-card__skeleton--info">
                            <div class="video-card__skeleton--right">
                                <p class="video-card__skeleton--text"></p>
                                <p class="video-card__skeleton--text short"></p>
                                <p class="video-card__skeleton--light"></p>
                            </div>
                        </div>
                    </div>
                    <!-- 实体内容 -->
                    <div class="video-card__wrap">
                        <a :href="$biliSiteHref('www', `/video/${item.video.vid}`)" target="_blank">
                            <div class="video-card__image">
                                <div class="video-card__image--wrap">
                                    <picture class="video-card__cover">
                                        <img :src="item.video.coverUrl" :alt="item.video.title">
                                    </picture>
                                </div>
                                <div class="video-card__mask">
                                    <div class="video-card__stats">
                                        <div class="video-card__stats--left">
                                            <span class="video-card__stats--item">
                                                <i class="iconfont icon-bofangshu"></i>
                                                <span class="video-card__stats--text">
                                                    {{ handleNum(item.stats.play) }}
                                                </span>
                                            </span>
                                            <span class="video-card__stats--item">
                                                <i class="iconfont icon-danmushu"></i>
                                                <span class="video-card__stats--text">
                                                    {{ handleNum(item.stats.danmu) }}
                                                </span>
                                            </span>
                                        </div>
                                        <div class="video-card__stats__duration">
                                            {{ handleDuration(item.video.duration) }}
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </a>
                        <div class="video-card__info">
                            <div class="video-card__info--right">
                                <h3 class="video-card__info--tit">
                                    <a :href="$biliSiteHref('www', `/video/${item.video.vid}`)" target="_blank" :title="item.video.title" v-html="highlightKeyword(item.video.title)">
                                    </a>
                                </h3>
                                <div class="video-card__info--bottom">
                                    <div class="video-card__info--icon-text" :style="'display: none;'">已关注</div>
                                    <a class="video-card__info--owner" :href="$biliSiteHref('space', `/${item.user.uid}`)" target="_blank">
                                        <i class="iconfont icon-uper" :style="''"></i>
                                        <span class="video-card__info--author">{{ item.user.nickname }}</span>
                                        <span class="video-card__info--date">
                                            · {{ handleDate(item.video.uploadDate) }}
                                        </span>
                                    </a>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
                <!-- 骨架屏 -->
                <div class="video-card" v-for="index in 30" :key="index" :style="loading ? '' : 'display: none;'">
                    <div class="video-card__skeleton loading_animation">
                        <div class="video-card__skeleton--cover"></div>
                        <div class="video-card__skeleton--info">
                            <div class="video-card__skeleton--right">
                                <p class="video-card__skeleton--text"></p>
                                <p class="video-card__skeleton--text short"></p>
                                <p class="video-card__skeleton--light"></p>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
            <div class="search-bottom flex_center">
                <el-pagination
                    background
                    layout="prev, pager, next"
                    :total="this.$store.state.matchingCount[0]"
                    :page-size="30"
                    :pager-count="7"
                    :current-page="page"
                    @current-change="pageChange"
                ></el-pagination>
            </div>
        </div>
    </div>
</template>

<script lang="ts">
import { handleTime, handleNum, handleDate, highlightKeyword } from '@/shared/utils/utils';

export default {
    name: "SearchVideo",
    data() {
        return {
            keyword: this.$route.query.keyword || this.$route.query.tag || '',
            tag: this.$route.query.tag || '',
            page: 1, // 当前页码
            videoList: [],  // 查询到的相关视频
            loading: true,  // 正在查询中
        }
    },
    computed: {
        _kw() {
            return this.$route.query.keyword || this.keyword || '';
        }
    },
    watch: {
        '$route.query.keyword'(val) {
            this.keyword = val || '';
            this.page = 1;
            this.searchVideos();
        },
        '$route.query.tag'(val) {
            this.tag = val || '';
            this.keyword = val || '';
            this.page = 1;
            this.searchVideos();
        }
    },
    methods: {
        // 查询相关视频
        async searchVideos() {
            this.videoList = [];
            this.loading = true;
            const keyword = this.keyword; // 由 axios params 自动编码，无需手动 encodeURIComponent
            const res = await this.$get("/search/video/only-pass", {
                params: {
                    keyword: keyword,
                    tag: this.tag || undefined,
                    page: this.page
                }
            });
            if (!res.data) return;
            this.videoList = res.data.data;
            this.loading = false;
            // console.log("查询到的相关视频列表：", this.videoList);
        },

        // 换页
        pageChange(page) {
            this.page = page;
            this.searchVideos();
        },

        // 处理播放时长
        handleDuration(time) {
            return handleTime(time);
        },

        // 处理大于一万的数字
        handleNum(number) {
            return handleNum(number);
        },

        // 处理投稿时间
        handleDate(date) {
            return handleDate(date);
        },

        // 高亮关键词
        highlightKeyword(text) {
            return highlightKeyword(this.keyword, text);
        },

    },
    created() {
        this.tag = this.$route.query.tag || '';
        if (this.keyword) {
            this.searchVideos();
        }
    },
    watch: {
        "keyword"(curr) {
            if (curr) {
                this.page = 1;
                this.searchVideos();
            }
        }
    }
}
</script>

<style scoped>
.search-page {
    padding-bottom: 30px !important;
    margin-top: 30px !important;
    position: relative;
}

/* 对齐 B 站 7 列区（≥2227px）：B站 .search-all-list 有效左右 padding 88px（本地 i_wrapper 96px，
   → 内容宽 2008 vs B站 2024，卡宽差 16px）。仅搜索页 7 列区覆盖，不改全局 i_wrapper。 */
@media (min-width: 2227px) {
    .search-page {
        padding-left: 88px !important;
        padding-right: 88px !important;
    }
}

.container {
    grid-gap: 16px;   /* 对齐 B 站：cell padding 0 8px → 卡间距 16px（原 20px 偏宽，卡宽随之对齐） */
    display: grid;
    position: relative;
    width: 100%;
}

/* 网格列数断点（对齐 B 站实测：4→5 @1136、5→6 @1727、6→7 @2227，inner 口径） */
@media (max-width: 1135.9px) {
    .container {
        grid-column: span 4;
        grid-template-columns: repeat(4,1fr);
    }
}

@media (min-width: 1136px) {
    .container {
        grid-column: span 5;
        grid-template-columns: repeat(5,1fr);
    }
}

@media (min-width: 1727px) {
    .container {
        grid-column: span 6;
        /* 对齐 B 站搜索结果密度：1920 视口下 B 站 `.video-list` 为 6 列、卡片 272px
           (getComputedStyle 真值 x96/384/672/960/1249/1537，list-item `col_xl_1_7`)，
           本地 1728 内容宽 6 等分 = 272 ⇒ 与 B 站一致（原 7 列为 229.7px 偏窄） */
        grid-template-columns: repeat(6,1fr);
    }
}

@media (min-width: 2227px) {
    .container {
        grid-column: span 7;
        grid-template-columns: repeat(7,1fr);
    }
}

.search-bottom {
    margin: 50px 0 20px;
}
</style>