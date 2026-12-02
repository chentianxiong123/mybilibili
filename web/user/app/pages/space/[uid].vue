<template>
    <div class="space">
        <HeaderBar :isFixHeaderBar="true" :isSpaceHeader="true"></HeaderBar>
        <div class="space-container">
            <!-- 头图部分 -->
            <div class="h">
                <div class="wrapper">
                    <div class="h-forbid" :style="`display: ${user.state === 1 ? '' : 'none'};`">
                        <div class="f-wrap">
                            <i class="f-icon"></i>
                            <span class="f-txt">该账号封禁中</span>
                        </div>
                    </div>
                    <div class="h-inner" :style="user.bg_url ? `background-image: url('${user.bg_url}');` : ''">
                        <div class="h-gradient"></div>
                        <div class="h-user">
                            <div class="h-info">
                                <div class="avatar-container">
                                    <VAvatar :img="user.avatar_url" :size="64" :auth="user.auth"></VAvatar>
                                    <a v-if="user.uid === this.$store.state.user.uid" href="/account-center/avatar" target="_blank" class="avatar-cover">更换头像</a>
                                </div>
                                <div class="h-basic">
                                    <div class="basic-top">
                                        <span class="h-name">{{ user.nickname }}</span>
                                        <span class="icon gender" :class="user.gender === 0 ? 'female' : user.gender === 1 ? 'male' : ''"></span>
                                        <VLevel :level="handleLevel(user.exp)" :size="12"></VLevel>
                                        <div class="vip-tag" v-if="user.vip !== 0">
                                            {{ user.vip === 1 ? '月度' : user.vip === 2 ? '季度' : '年度' }}大会员
                                        </div>
                                    </div>
                                    <div class="basic-bottom">
                                        <h4 class="h-sign" :title="user.description">{{ user.description }}</h4>
                                    </div>
                                </div>
                            </div>
                        </div>
                        <div class="h-action" v-if="user.uid !== this.$store.state.user.uid">
                            <div class="h-f-btn h-follow" :class="{'h-followed': isFollowing}" @click="toggleFollow">{{ followLoading ? '…' : isFollowing ? '已关注' : '关注' }}</div>
                            <div class="h-f-btn h-message" @click="createChat">发消息</div>
                            <div class="be-dropdown h-add-to-black">
                                <i class="iconfont icon-gengduo"></i>
                            </div>
                        </div>
                        <div class="h-owner-actions" v-if="user.uid === this.$store.state.user.uid">
                            <a class="h-edit-profile" href="/account-center/info" target="_blank">编辑资料</a>
                            <button type="button" title="更换头图" aria-label="更换头图" class="space-theme-trigger" @click="themeShow = !themeShow">
                                <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.5"><path d="m8 3-5 3 3 5 2-1v11h8V10l2 1 3-5-5-3a4 4 0 0 1-8 0Z"/></svg>
                            </button>
                        </div>
                    </div>
                    <!-- 更换主题面板 -->
                    <div class="space-theme" :class="{'theme-show': themeShow}" v-if="user.uid === this.$store.state.user.uid">
                        <div class="theme-header">
                            <span class="theme-header-title">头图</span>
                            <div class="theme-close" @click="themeShow = false">
                                <i class="iconfont icon-close"></i>
                            </div>
                        </div>
                        <div class="theme-panel">
                            <div class="wrapper">
                                <div class="theme-list">
                                    <div
                                        v-for="theme in profileThemes"
                                        :key="theme.id"
                                        class="theme-item"
                                        :class="{'theme-active': user.bg_url === theme.imageUrl}"
                                        @click="selectTheme(theme)"
                                    >
                                        <img :src="theme.imageUrl" :alt="theme.title" />
                                        <span class="theme-title">{{ theme.title }}</span>
                                    </div>
                                    <div v-if="profileThemes.length === 0" class="theme-empty">暂无可用头图</div>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
            <!-- 导航栏 -->
            <div class="n">
                <div class="wrapper n-wrapper">
                    <div class="n-inner">
                        <!-- 左边 -->
                        <div class="n-tab-links" @mouseleave="hoverIdx = -1">
                            <div class="n-btn n-index" :class="{'active': navIdx === 0 || navIdx === 6 || navIdx === 7}" @click="clickNavItem('')" @mouseenter="hoverIdx = 0">
                                <svg t="1711032641627" class="icon" viewBox="0 0 1024 1024" version="1.1" xmlns="http://www.w3.org/2000/svg" p-id="4449" id="mx_n_1711032641627" width="20" height="20"><path d="M737.84 961.23h-82.29a42.11 42.11 0 0 1-42.07-42.07V723.7c0-38.92-23.8-65.08-59.23-65.08h-69.16c-35.43 0-59.23 26.15-59.23 65.08v195.47a42.11 42.11 0 0 1-42.07 42.07H301.5c-79.27 0-143.77-64.49-143.77-143.77V488.28H48.23a29.85 29.85 0 0 1-19.11-52.78L443.51 90.28l0.34-0.26A113.33 113.33 0 0 1 582 90l0.67 0.54L996.74 435.5a29.85 29.85 0 0 1-19.11 52.79h-96v329.17c-0.02 79.28-64.52 143.77-143.79 143.77z" fill="#00c091" p-id="4450"></path></svg>
                                <span class="n-text">主页</span>
                            </div>
                            <div class="n-btn n-dynamic" :class="{'active': navIdx === 1}" @click="clickNavItem('/dynamic')" @mouseenter="hoverIdx = 1">
                                <svg t="1711032716486" class="icon" viewBox="0 0 1024 1024" version="1.1" xmlns="http://www.w3.org/2000/svg" p-id="5055" id="mx_n_1711032716487" width="20" height="20"><path d="M968.96 414.56l-129.12-163.2c-7.68-12-20.64-16.8-35.04-16.8h-223.68c-23.04 0.48-37.92 19.2-37.92 42.72v165.12c0.48 23.04 17.76 41.28 40.8 41.28h350.4c33.12-0.48 52.32-41.28 34.56-69.12zM750.56 538.88h-166.08c-23.04 0.48-41.76 19.68-41.28 43.2v351.36c0.48 33.12 44.64 53.28 72 35.04l162.24-130.56c12-9.12 14.88-21.6 14.88-36v-221.76c-0.48-23.04-18.24-41.76-41.76-41.28zM440.48 538.88H90.56c-33.12 0-53.28 36-35.52 63.84l127.2 164.64c7.68 12.48 21.12 19.2 35.52 19.2h222.72c23.04 0 41.76-18.24 41.76-41.76v-165.12c0-22.56-18.72-40.8-41.76-40.8zM416.96 55.04L250.88 187.52c-16.8 12.96-16.8 21.6-16.8 36.48v217.92c0 23.04 19.2 42.24 42.24 41.76h165.6c23.04 0 39.84-20.16 39.84-43.2v-350.4c0.48-33.12-36.48-52.8-64.8-35.04z" p-id="5056" fill="#00a1d6"></path></svg>
                                <span class="n-text">动态</span>
                            </div>
                            <div class="n-btn n-video" :class="{'active': navIdx === 2 || navIdx === 3}" @click="clickNavItem('/video')" @mouseenter="hoverIdx = 2">
                                <svg t="1711032896288" class="icon" viewBox="0 0 1024 1024" version="1.1" xmlns="http://www.w3.org/2000/svg" p-id="4273" width="20" height="20"><path d="M672.42666667 81.23733334c16.29866667-13.344 40.32-10.95466667 53.67466666 5.344 12.448 15.2 11.31733333 37.38666667-2.63466666 51.232l-57.952 57.89866666h154.98666666c72.62933333-0.032 132.32 57.29066667 135.232 129.856v448.36266667c0 74.72-60.56533333 135.28533333-135.28533333 135.28533333H205.68533333C130.976 909.20533334 70.4 848.64 70.4 773.93066667V331.09333334c0-74.72 60.56533333-135.28533333 135.28533333-135.28533334h130.58133334l-57.89866667-57.89866666c-14.944-14.83733333-15.04-38.98666667-0.20266667-53.93066667 13.84533333-13.952 36.032-15.09333333 51.232-2.63466667l2.88 2.656 111.81866667 111.81866667h113.52533333L669.44 84l2.98666667-2.76266666zM414.76266667 429.46133334v245.93066666c0.04266667 20.39466667 16.59733333 36.88533333 36.992 36.85333334 7.65866667-0.01066667 15.11466667-2.41066667 21.35466666-6.848l172.20266667-122.944c16.56533333-11.82933333 20.40533333-34.85866667 8.576-51.424a36.97813333 36.97813333 0 0 0-8.576-8.576L473.09866667 399.52c-16.608-11.82933333-39.65866667-7.95733333-51.488 8.65066667a36.9088 36.9088 0 0 0-6.848 21.23733333v0.05333334z" fill="#02b5da" p-id="4274"></path></svg>
                                <span class="n-text">投稿</span>
                                <span class="n-num">{{ worksCount }}</span>
                            </div>
                            <div class="n-btn n-collection" :class="{'active': navIdx === 8}" @click="clickNavItem('/collections')" @mouseenter="hoverIdx = 3">
                                <svg t="1711032896288" class="icon" viewBox="0 0 1024 1024" version="1.1" xmlns="http://www.w3.org/2000/svg" p-id="4273" width="20" height="20"><path d="M512 64a448 448 0 1 0 0 896 448 448 0 0 0 0-896z m-106.7 106.7a384 384 0 1 1 0 682.6 384 384 0 0 1 0-682.6zM512 298.7c-117.8 0-213.3 95.5-213.3 213.3S394.2 725.3 512 725.3 725.3 629.8 725.3 512 629.8 298.7 512 298.7z" fill="#00aeec" p-id="4274"></path></svg>
                                <span class="n-text">合集和系列</span>
                            </div>
                            <div class="n-btn n-favlist" :class="{'active': navIdx === 4}" @click="clickNavItem('/favlist')" @mouseenter="hoverIdx = 4">
                                <svg t="1711032962919" class="icon" viewBox="0 0 1024 1024" version="1.1" xmlns="http://www.w3.org/2000/svg" p-id="4526" width="20" height="20"><path d="M958.0302582 397.55763037c-7.9058083-22.83900117-28.10954004-40.40746348-51.82696406-43.92115576l-234.53897256-36.01534746L570.64566377 99.77219404C560.10458604 76.93319287 537.26558487 62 511.79131513 62c-25.4742706 0-48.31327177 14.93319287-58.85434862 37.77219404L351.03988408 317.62112715 117.37933526 353.63647461c-23.71742402 3.51369229-43.92115576 20.20373174-51.82696407 43.92115576-7.9058083 22.83900117-1.75684658 49.19169463 14.93319287 65.88173408l171.29250792 176.56304678-39.52904063 245.08004942c-4.39211602 24.59584687 6.14896172 49.19169463 26.35269345 64.1248875 11.41950058 7.9058083 24.59584687 12.29792344 37.77219405 12.29792343 10.54107773 0 21.96057832-2.63526943 31.62323232-7.9058083L511.79131513 843.79657432l203.7941631 109.80288984c9.66265401 5.27053887 21.08215459 7.9058083 31.62323232 7.9058083 13.17634717 0 26.35269346-4.39211602 37.77219404-12.29792344 20.20373174-14.93319287 30.74480948-39.52904063 26.35269346-64.1248875l-39.52904063-245.08004941 172.17093076-176.56304678C959.78710479 445.87090214 965.93606651 420.39663154 958.0302582 397.55763037z" fill="#f3a034" p-id="4527"></path></svg>
                                <span class="n-text">收藏</span>
                                <span class="n-num">{{ this.$store.state.userFavList.length }}</span>
                            </div>
                            <div class="n-btn n-bangumi" @click="$message.info('追番追剧功能暂未开放')" @mouseenter="hoverIdx = 6">
                                <svg class="icon" viewBox="0 0 1024 1024" width="20" height="20"><path d="M800 192h-96l96-96-36-36-140 132H400L260 60l-36 36 96 96H224c-35.35 0-64 28.65-64 64v576c0 35.35 28.65 64 64 64h576c35.35 0 64-28.65 64-64V256c0-35.35-28.65-64-64-64z m0 640H224V256h576v576z M320 384h256v128H320z M320 576h256v128H320z" fill="#00a1d6"/></svg>
                                <span class="n-text">追番追剧</span>
                            </div>
                            <div class="n-btn n-setting" v-if="this.$store.state.user.uid === user.uid" :class="{'active': navIdx === 5}" @click="clickNavItem('/setting')" @mouseenter="hoverIdx = 5">
                                <svg t="1711033098114" class="icon" viewBox="0 0 1024 1024" version="1.1" xmlns="http://www.w3.org/2000/svg" p-id="5289" width="20" height="20"><path d="M882.34150875 504.54345955c0-49.57218555 27.61681646-93.75909188 71.66563872-110.19109768-22.09345317-77.18900202-66.14227541-148.85464074-121.23782427-203.95018957-38.52545897 27.61681646-93.62100781 33.00209567-137.80791415 11.0467266-44.04882225-27.61681646-66.14227541-71.66563872-60.61891213-121.23782427-38.52545897-11.04672658-82.7123653-16.57008987-121.23782427-16.57008988-44.04882225 0-82.7123653 5.5233633-121.23782426 16.57008988 5.5233633 44.04882225-16.57008987 93.62100781-60.61891212 121.23782427s-99.14437109 22.09345317-137.80791414-11.0467266c-55.09554883 55.09554883-99.14437109 126.76118755-121.23782426 203.95018957 44.04882225 16.57008987 71.66563872 60.61891214 71.66563872 110.19109768s-27.61681646 93.62100781-71.66563872 110.19109769c22.09345317 77.18900202 66.14227541 148.85464074 121.23782426 203.95018957 38.52545897-27.61681646 93.62100781-33.00209567 137.80791414-11.0467266 44.04882225 27.61681646 66.14227541 71.66563872 60.61891212 121.23782426 38.52545897 11.04672658 82.7123653 16.57008987 121.23782426 16.5700899 44.04882225 0 82.7123653-5.5233633 121.23782427-16.5700899-5.5233633-44.04882225 16.57008987-93.62100781 60.61891213-121.23782426s99.14437109-22.09345317 137.80791415 11.0467266c55.09554883-55.09554883 99.14437109-126.76118755 121.23782427-203.95018957-44.18690634-16.43200579-71.66563872-60.61891214-71.66563872-110.19109769zM513.10467265 686.40019595c-104.66773438 0-187.3800997-82.7123653-187.38009967-181.8567364 0-99.14437109 82.7123653-181.85673639 187.38009967-181.85673638 104.66773438 0 187.3800997 82.7123653 187.3800997 181.85673638-0.13808409 99.28245518-82.7123653 181.85673639-187.3800997 181.8567364z m0-71.66563871c60.8950803 0 110.19109769-49.29601739 110.19109769-110.19109769 0-60.8950803-49.29601739-110.19109769-110.19109769-110.19109768-60.8950803 0-110.19109769 49.29601739-110.19109768 110.19109768-0.13808409 60.8950803 49.29601739 110.19109769 110.19109768 110.19109769z m0 0" fill="#43beed" p-id="5290"></path></svg>
                                <span class="n-text">设置</span>
                            </div>
                        </div>
                        <!-- 搜索框（B站 .nav-search 150×30，placeholder 搜索视频、动态，tab 后 40px） -->
                        <div class="n-search">
                            <svg class="icon" viewBox="0 0 1024 1024" width="14" height="14"><path d="M448 768A320 320 0 1 0 448 128a320 320 0 0 0 0 640z m297.6-86.4l182.4 182.4a48 48 0 0 1-67.2 67.2L678.4 748.8A382.7 382.7 0 1 1 745.6 681.6z" fill="#9499a0"/></svg>
                            <input type="text" placeholder="搜索视频、动态" />
                        </div>
                        <!-- 右边 -->
                        <div class="n-statistics">
                            <div class="n-data n-follow" :class="{'active': navIdx === 6}" @click="clickNavItem('/fans/follow')" :title="user.followsCount">
                                <p class="n-data-k">关注数</p>
                                <p class="n-data-v">{{ handleNum(user.followsCount) }}</p>
                            </div>
                            <div class="n-data n-fans" :class="{'active': navIdx === 7}" @click="clickNavItem('/fans/fans')" :title="user.fansCount">
                                <p class="n-data-k">粉丝数</p>
                                <p class="n-data-v">{{ handleNum(user.fansCount) }}</p>
                            </div>
                            <div class="n-data" :title="user.loveCount">
                                <p class="n-data-k">获赞数</p>
                                <p class="n-data-v">{{ handleNum(user.loveCount) }}</p>
                            </div>
                            <div class="n-data" :title="user.playCount">
                                <p class="n-data-k">播放数</p>
                                <p class="n-data-v">{{ handleNum(user.playCount) }}</p>
                            </div>
                        </div>
                    </div>
                    <div class="n-cursor" :style="`width: ${barWidth}px; left: ${barLeft}px;`"></div>
                </div>
            </div>
            <div class="s-space" v-if="user.uid">
                <div class="wrapper">
                    <div class="col-full" v-if="navIdx === 2 || navIdx === 3">
                        <div class="contribution-sidenav">
                            <div class="nav-container playlist-container">
                                <div class="contribution-list-container">
                                    <ul class="contribution-list">
                                        <li class="contribution-item" :class="{'cur': navIdx === 2}" @click="clickNavItem('/video')">
                                            <a class="text">视频</a>
                                            <span class="num">{{ worksCount }}</span>
                                        </li>
                                        <li class="contribution-item" :class="{'cur': navIdx === 3}" @click="clickNavItem('/article')">
                                            <a class="text">图文</a>
                                            <span class="num">{{ 0 }}</span>
                                        </li>
                                    </ul>
                                </div>
                            </div>
                        </div>
                        <div class="main-content">
                            <NuxtPage />
                        </div>
                    </div>
                    <NuxtPage v-else />
                </div>
            </div>
        </div>
    </div>
</template>

<script lang="ts">
import { hasAuthSession, getCurrentUserId } from "@/utils/auth.ts"
import HeaderBar from '@/components/site/headerBar/HeaderBar.vue';
import VAvatar from '@/components/site/avatar/VAvatar.vue';
import VLevel from '@/components/site/UserCard/VLevel.vue';
import { handleNum, handleLevel } from '@/shared/utils/utils';
import { ElMessage } from 'element-plus';
import { followApi } from '@/api/creator';
import { getUserProfileBackground } from '@/api/banner';

export default {
    name: "SpaceView",
    components: {
        HeaderBar,
        VAvatar,
        VLevel,
    },
    data() {
        return {
            user: {},   // 用户信息
            worksCount: 0,  // 用户投稿数
            themePosX: 0,   // 右上角的样式动画效果
            timer: null,
            themeShow: false,   // 是否展开更换头图的抽屉
            hoverIdx: -1,   // 悬停导航栏
            mounted: false,
            isFollowing: false,   // 是否已关注
            followLoading: false,
            profileThemes: [],   // 可选头图列表
        }
    },
    computed: {
        barWidth() {
            const list = ['.n-index', '.n-dynamic', '.n-video', '.n-collection', '.n-favlist', '.n-setting', '.n-bangumi'];
            let target = '.n-index';
            if (this.hoverIdx >= 0) {
                target = list[this.hoverIdx];
            } else if (this.navIdx < 9) {
                target = list[this.tabCursor];
            }
            if (!this.mounted) return 0;
            return document.querySelector(target || '.n-index')?.clientWidth || 0;
        },

        barLeft() {
            const list = ['.n-index', '.n-dynamic', '.n-video', '.n-collection', '.n-favlist', '.n-setting', '.n-bangumi'];
            let target = '.n-index';
            if (this.hoverIdx >= 0) {
                target = list[this.hoverIdx];
            } else if (this.navIdx < 9) {
                target = list[this.tabCursor];
            }
            if (!this.mounted) return 0;
            return (document.querySelector(target || '.n-index')?.getBoundingClientRect().left || 0) - (document.querySelector(".n-wrapper")?.getBoundingClientRect().left || 0);
        },

        // navIdx(含 article/fans 等子页) → 顶部 tab 的下标(0:index 1:dynamic 2:video 3:collection 4:favlist 5:setting)
        tabCursor() {
            const map = [0, 1, 2, 2, 4, 5, 0, 0, 3];
            return this.navIdx < map.length ? map[this.navIdx] : 0;
        },

        // 当前导航栏
        navIdx() {
            const part = this.$route.path.split('/');
            return !part[3] ? 0 :
                    part[3] === '' ? 0 :
                    part[3] === 'dynamic' ? 1 :
                    part[3] === 'video' ? 2 :
                    part[3] === 'article' ? 3 :
                    part[3] === 'collections' ? 8 :
                    part[3] === 'favlist' ? 4 :
                    part[3] === 'setting' ? 5 :
                    part[3] === 'fans' ? part[4] === 'follow' ? 6 : 7 : 0
        }
    },
    methods: {
        // 获取用户信息
        async getUserInfo(uid) {
            const res = await this.$get("/user/info/get-one", {
                params: { uid: uid },
            });
            if (!res.data) return;
            if (!res.data.data) {
                this.$router.push('/404');
                return;
            } else if (res.data.data.state === 2) {
                this.$router.push('/404');  // 账号已注销
                return;
            }
            this.user = res.data.data;
        },

        // 获取用户的收藏夹列表
        async getUserFavList(uid) {
            let res;
            if (!hasAuthSession()) {
                res = await this.$get("/favorite/get-all/visitor", {
                    params: { uid: uid },
                });
            } else {
                res = await this.$get("/favorite/get-all/user", {
                    params: { uid: uid }
                });
            }
            if (!res.data) return;
            // 将默认置顶
            const defaultFav = res.data.data.find(item => item.type === 1);
            const list = res.data.data.filter(item => item.type !== 1);
            list.unshift(defaultFav);
            this.$store.state.userFavList = list;
            // console.log(this.$store.state.userFavList)
        },

        // 获取用户投稿数
        async getUserWorksCount(uid) {
            const res = await this.$get("/video/user-works-count", {
                params: { uid: uid }
            });
            if (!res.data) return;
            this.worksCount = res.data.data;
        },

        // 上报空间访问（数据中心空间访客指标，失败静默）
        async recordSpaceVisit(uid) {
            try {
                await this.$post("/space/visit", { host_user_id: Number(uid) });
            } catch (e) {
                // 上报失败不打扰用户
            }
        },

        // 获取用户主页背景图列表
        async getUserProfileBg() {
            try {
                const res = await getUserProfileBackground();
                const list = Array.isArray(res?.data) ? res.data : [];
                if (!list.length) return;
                this.profileThemes = list;
                // 取在用的第一张作为当前背景
                const active = list.find(b => b.status === 1) || list.find(b => b.imageUrl);
                if (active && active.imageUrl) {
                    this.user.bg_url = active.imageUrl;
                }
            } catch (e) {
                // 静默失败，使用默认背景
            }
        },

        // 选择头图
        selectTheme(theme) {
            if (theme && theme.imageUrl) {
                this.user.bg_url = theme.imageUrl;
            }
        },

        // 检查关注状态
        async checkFollowStatus(uid) {
            this.isFollowing = false;
            if (!hasAuthSession() || !uid || uid === this.$store.state.user.uid) return;
            try {
                const res = await followApi.checkFollow(uid);
                this.isFollowing = !!(res && (res.data?.following ?? res.following));
            } catch (e) {
                this.isFollowing = false;
            }
        },

        // 关注 / 取关
        async toggleFollow() {
            if (!hasAuthSession()) {
                this.$store.state.openLogin = true;
                return;
            }
            const uid = Number(this.user.uid);
            if (!uid || this.followLoading) return;
            this.followLoading = true;
            try {
                if (this.isFollowing) {
                    await followApi.unfollow(uid);
                    this.isFollowing = false;
                    ElMessage.success('已取消关注');
                } else {
                    await followApi.follow(uid);
                    this.isFollowing = true;
                    ElMessage.success('关注成功');
                }
            } catch (e) {
                ElMessage.error('操作失败，请稍后重试');
            } finally {
                this.followLoading = false;
            }
        },

        // 创建聊天
        createChat() {
            if (!this.$store.state.user.uid) {
                this.$store.state.openLogin = true;
                this.$nextTick(() => {
                    this.$store.state.openLogin = false;
                });
                return;
            }
            this.openNewPage(`/message/whisper/${this.user.uid}`);
        },

        // 打开新标签页
        openNewPage(route) {
            window.open(this.$router.resolve(route).href, '_blank');
        },

        // 开始计时器
        startTimer(isIncrease) {
            // 清除之前的计时器
            if (this.timer) clearInterval(this.timer);
            // 设置计时器，每 0.02 秒执行一次
            this.timer = setInterval(() => {
                // 根据移入移出状态，增加或减少 themePosX
                if (isIncrease && this.themePosX <522) {
                    this.themePosX += 58;
                } else if (!isIncrease && this.themePosX > 0) {
                    this.themePosX -= 58;
                } else {
                    // 达到最大步数或者达到最大/最小位置时停止计时器
                    clearInterval(this.timer);
                }
            }, 20);
        },

        // 点击导航栏跳转页面
        clickNavItem(path) {
            const absPath = `/space/${this.$route.params.uid}${path}`;
            if (this.$route.path === absPath) return;
            this.$router.push(absPath);
        },

        // 处理大于一万的数字
        handleNum(number) {
            return handleNum(number);
        },

        // 计算用户等级
        handleLevel(exp) {
            return handleLevel(exp);
        },
    },
    async created() {
        if (this.$route.path === "/space" || this.$route.path === "/space/") {
            if (hasAuthSession()) {
                try {
                    // uid 来自可读的 user_info cookie（token 是 HttpOnly，JS 拿不到）
                    const uid = getCurrentUserId();
                    if (!uid) throw new Error("no uid");
                    this.$router.push(`/space/${uid}`);
                } catch (e) {
                    console.error("resolve uid exception:", e)
                    this.$router.push("/");
                }
            } else {
                this.$router.push("/");
            }
            } else {
                // 判断路由参数合法性
                const uid = Number(this.$route.params.uid);
                if (uid && uid !== 0) {
                    await this.getUserFavList(uid);
                    await this.getUserInfo(uid);
                    await this.getUserWorksCount(uid);
                    await this.getUserProfileBg();
                    this.recordSpaceVisit(uid);
                    this.checkFollowStatus(uid);
                } else {
                    this.$router.push('/404');
                }
        }
    },
    mounted() {
        this.mounted = true;
    },
    watch: {
        async "$route.params.uid"(curr) {
            if (!curr) return;
            // 判断路由参数合法性
            const uid = Number(curr);
            if (uid && uid !== 0) {
                await this.getUserFavList(uid);
                await this.getUserInfo(uid);
                await this.getUserWorksCount(uid);
                this.recordSpaceVisit(uid);
                this.checkFollowStatus(uid);
            } else {
                this.$router.push('/404');
            }
        }
    },
}
</script>

<style scoped>
/* The space page owns its white canvas; the surrounding site stays gray. */
.space {
    --space-gutter: 60px;
    --space-aside-width: 240px;
    position: relative;
    max-width: 2560px;
    min-width: 1100px;
    min-height: 100vh;
    margin: 0 auto;
    background: #fff;
}

.space :deep(.header-bar) {
    position: absolute;
    background: transparent;
    box-shadow: none;
    animation: none;
}

.space :deep(.slide-down .entry-title),
.space :deep(.slide-down .default-entry),
.space :deep(.slide-down .download-entry),
.space :deep(.slide-down .right-entry--outside),
.space :deep(.slide-down .right-entry--outside .iconfont) {
    color: #fff;
}

.space :deep(.header-bar .logo img) {
    content: url('@/assets/site/img/logo-white.png');
}

.space :deep(.upload-buttom) {
    background: #fb7299;
}

.space :deep(.upload-buttom:hover) {
    background: #ff8db1;
}

@media (min-width: 1560px) {
    .space { --space-gutter: 140px; }
}

@media (min-width: 1760px) {
    .space { --space-aside-width: 300px; }
}

.space-container {
    width: auto;
    padding: 0;
    margin: 0 auto;
    display: flex;
    justify-content: center;
    flex-direction: column;
    box-sizing: content-box;
    position: relative;
}

.h {
    position: relative;
    z-index: 10;
}

.wrapper {
    width: calc(100% - 2 * var(--space-gutter));
    max-width: 1980px;
    margin: 0 auto;
    position: relative;
}

/* The banner spans the canvas, while its profile content aligns with the tabs. */
.h > .wrapper {
    width: 100%;
    max-width: none;
}

.h-forbid {
    height: 42px;
    margin: 10px 0;
    background-color: #e5e9ef;
    border-radius: 4px;
}

.h-forbid .f-wrap {
    width: 203px;
    margin: 0 auto;
}

.h-forbid .f-wrap .f-icon {
    background-image: url('~/assets/site/img/bilibili/icons1.png');
    background-position: -664px -458px;
    display: inline-block;
    width: 80px;
    height: 42px;
    margin-right: 20px;
}

.h-forbid .f-wrap .f-txt {
    font-size: 14px;
    color: #222;
    line-height: 42px;
    display: inline-block;
    vertical-align: top;
}

.h-inner {
    background: linear-gradient(135deg, #e4e9f2 0%, #f2f3f5 100%);
    background-position: 50%;
    background-size: cover;
    transition: background-image .2s ease, background-size 1s ease;
    height: 200px;
    display: flex;
    align-items: flex-end;
    position: relative;
}

.h-inner::before {
    content: '';
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 106px;
    background: linear-gradient(rgba(0, 0, 0, .7), rgba(0, 0, 0, 0));
    pointer-events: none;
}

.h-gradient {
    position: absolute;
    bottom: 0;
    left: 0;
    width: 100%;
    height: 117px;
    background: linear-gradient(rgba(0, 0, 0, 0), rgba(0, 0, 0, .5));
    pointer-events: none;
}

.h-user {
    position: relative;
    z-index: 1;
    width: calc(100% - 2 * var(--space-gutter));
    max-width: 1980px;
    margin: 0 auto;
}

.h-info {
    margin-left: 0;
    padding-bottom: 22px;
    display: -ms-flexbox;
    display: flex;
    -ms-flex-align: center;
    align-items: center;
}

.avatar-container {
    position: relative;
    flex: 0 0 68px;
    height: 64px;
}

.avatar-container :deep(.v-avatar > img) {
    border: 2px solid hsla(0, 0%, 100%, .4);
    box-sizing: border-box;
}

.avatar-cover {
    position: absolute;
    top: 0;
    left: 0;
    width: 64px;
    height: 64px;
    background: rgba(0, 0, 0, .6);
    font-size: 12px;
    color: #fff;
    line-height: 64px;
    text-align: center;
    opacity: 0;
    border-radius: 50%;
    transition: opacity .2s;
}

.avatar-container:hover .avatar-cover {
    opacity: 1;
}

.h-basic {
    margin-left: 22px;
}

.basic-top {
    display: inline-flex;
    align-items: center;
}

.h-name {
    display: inline-block;
    margin-right: 5px;
    font-weight: 700;
    line-height: 24px;
    font-size: 24px;
    vertical-align: middle;
    color: #fff;
}

.icon {
    vertical-align: middle;
    background-repeat: no-repeat;
    display: inline-block;
    background-image: url('~/assets/site/img/bilibili/icons1.png');
}

.gender {
    display: none;
    width: 21px;
    height: 18px;
    margin-right: 5px;
    vertical-align: middle;
    background-position: -212px -922px;
}

.gender.male {
    display: inline-block;
    background-position: -212px -472px;
}

.gender.female {
    display: inline-block;
    background-position: -211px -404px;
}

.vip-tag {
    display: inline-block;
    box-sizing: border-box;
    max-width: 58px;
    height: 16px;
    color: #fff;
    background: var(--brand_pink);
    border-radius: 2px;
    line-height: 16px;
    font-size: 10px;
    padding: 0 3px;
    margin-left: 10px;
    overflow: hidden;
    white-space: nowrap;
    cursor: pointer;
}

.basic-bottom {
    margin-top: 10px;
}

.h-sign {
    background: transparent;
    border-radius: 4px;
    border: none;
    box-shadow: none;
    color: hsla(0, 0%, 100%, .8);
    font-size: 12px;
    font-family: Microsoft Yahei;
    line-height: 17px;
    height: 17px;
    margin-left: -5px;
    padding: 0 5px;
    position: relative;
    top: -1px;
    width: 730px;
    font-weight: 400;
}

.h-action {
    position: absolute;
    bottom: 0;
    right: 0;
    z-index: 1;
}

.be-dropdown {
    position: relative;
    display: inline-block;
    cursor: pointer;
}

.h-f-btn {
    background: rgba(0, 0, 0, .45);
    box-shadow: 0 0 0 2px hsla(0,0%,100%,.3);
    border-radius: 4px;
    color: #fff;
    cursor: pointer;
    font-size: 14px;
    float: left;
    text-align: center;
    margin: 0 20px 17px 0;
    width: 76px;
    line-height: 30px;
}

.h-f-btn:hover {
    background: rgba(0, 0, 0, .5);
}

.h-follow {
    background: #00a1d6;
    box-shadow: 0 0 0 2px #fff;
    color: #fff;
}

.h-follow:hover {
    background: #00a1d6;
}

.h-followed,
.h-followed:hover {
    background: rgba(255, 255, 255, .3);
    box-shadow: 0 0 0 2px #fff;
    color: #fff;
}

.h-add-to-black {
    float: left;
    height: 30px;
    width: 30px;
    display: flex;
    justify-content: center;
    align-items: center;
}

.h-add-to-black .icon-gengduo {
    color: #fff;
    font-size: 20px;
}

.h-owner-actions {
    position: absolute;
    right: max(var(--space-gutter), calc((100% - 1980px) / 2));
    bottom: 22px;
    display: flex;
    gap: 8px;
    z-index: 2;
}

.h-edit-profile, .space-theme-trigger {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    box-sizing: border-box;
    height: 32px;
    padding: 0 12px;
    border: 1px solid rgba(255, 255, 255, .5);
    border-radius: 4px;
    background: rgba(255, 255, 255, .1);
    color: #fff;
    font-size: 12px;
    cursor: pointer;
}

.space-theme-trigger {
    width: 32px;
    padding: 0;
}

.space-theme {
    transition: bottom .4s ease;
    position: fixed;
    left: 0;
    bottom: -600px;
    width: 100%;
    z-index: 1000;
    background: rgba(0, 0, 0, .8);
    color: #fff;
}

.space-theme.theme-show {
    bottom: 0;
}

.theme-header {
    line-height: 52px;
    height: 52px;
}

.theme-header-title {
    font-size: 18px;
    margin-left: 130px;
}

.theme-close {
    position: absolute;
    width: 25px;
    height: 25px;
    display: flex;
    align-items: center;
    justify-content: center;
    right: 120px;
    top: 14px;
    cursor: pointer;
}

.theme-close .icon-close {
    font-size: 25px;
}

.theme-panel {
    background: #111;
    padding: 25px 0 15px;
    position: relative;
}

.theme-list {
    position: relative;
    height: 280px;
    overflow-x: auto;
    overflow-y: hidden;
    white-space: nowrap;
    display: flex;
    gap: 12px;
    padding: 0 130px;
    align-items: flex-start;
}

.theme-item {
    display: inline-flex;
    flex-direction: column;
    align-items: center;
    cursor: pointer;
    flex-shrink: 0;
    border: 2px solid transparent;
    border-radius: 6px;
    overflow: hidden;
    transition: border-color .2s;
}

.theme-item:hover {
    border-color: rgba(255, 255, 255, .5);
}

.theme-item.theme-active {
    border-color: #00a1d6;
}

.theme-item img {
    width: 180px;
    height: 100px;
    object-fit: cover;
    display: block;
}

.theme-title {
    font-size: 12px;
    color: #ccc;
    padding: 4px 8px;
    text-align: center;
    max-width: 180px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    background: #222;
    width: 100%;
}

.theme-empty {
    width: 100%;
    text-align: center;
    color: #666;
    font-size: 14px;
    line-height: 280px;
}

.n {
    background: #fff;
    position: sticky;
    top: 0;
    z-index: 20;
}

.s-space {
    padding: 30px 0 48px;
    flex: 1;
}

.n-inner {
    height: 64px;   /* B站 .nav-bar h64 */
    background: #fff;
    display: flex;
    align-items: center;
    justify-content: flex-start;   /* tab 左、搜索框在 tab 后、统计靠右（B站 .nav-bar__main 同构） */
    padding: 0;   /* B站 tab 起点 x140 = 内容区左缘，padding 20 会推到 160 */
    font-size: 0;
    font-family: PingFang SC, Helvetica Neue, Microsoft YaHei, sans-serif;
}

.n-tab-links {
    display: flex;
    align-items: center;
    flex: none;
    gap: 30px;
}

.n-btn {
    display: inline-flex;
    align-items: center;
    font-size: 0;
    line-height: 64px;
    margin-right: 0;
    white-space: nowrap;
    position: relative;
    transition: color .2s ease, background-color .2s ease;
    cursor: pointer;
}

.n-btn svg {
    margin-right: 4px;
}

.n-btn.active, .n-btn:hover {
    color: #00a1d6;
}

.n-text {
    font-size: 16px;   /* B站 .nav-tab__item 字号 16px */
}

.n-num {
    margin-left: 5px;
    font-size: 12px;
    color: #99a2aa;
    font-family: Arial;
}

.n-num, .n-text {
    vertical-align: middle;
}

.n-statistics {
    display: flex;
    flex: none;
    height: 64px;
    margin-left: auto;   /* 统计靠右（flex 下 float 失效，用 margin-left:auto） */
}

/* Space search: aligned after the tabs, with the icon at the right. */
.n-search {
    margin-left: 30px;
    width: 150px;
    border: 1px solid #e3e5e7;
    border-radius: 4px;
    padding: 0 8px;
    box-sizing: border-box;
    height: 30px;
    display: flex;
    align-items: center;
    flex: none;
}
.n-search .icon {
    flex: none;
    margin-right: 6px;
    order: 1;
    margin-left: 6px;
    margin-right: 0;
}
.n-search input {
    border: 0;
    background: transparent;
    outline: none;
    font-size: 12px;
    color: #18191c;
    width: 100%;
    min-width: 0;
    padding: 0;
    line-height: 28px;
}
.n-search input::placeholder {
    color: #9499a0;
}

.n-data {
    display: -ms-flexbox;
    display: flex;
    -ms-flex-direction: column;
    flex-direction: column;
    -ms-flex-pack: center;
    justify-content: center;
    float: left;
    height: 64px;
    min-width: 40px;
    padding: 10px 5px;
    text-align: center;
    box-sizing: border-box;
}

.n-data .n-data-k {
    line-height: 14px;
    font-size: 12px;
    color: #99a2aa;
}

.n-data .n-data-v {
    line-height: 16px;
    margin-top: 5px;
    color: #222;
    font-size: 12px;
}

.n-data.active .n-data-k, .n-data.active .n-data-v {
    color: #00a1d6;
}

.n-follow, .n-fans {
    cursor: pointer;
}

.n-follow:hover p, .n-fans:hover p {
    color: #00a1d6;
}

@media (max-width: 1399px) {
    .space :deep(.download-entry) { display: none; }
}

@media (max-width: 1559.9px) {
    .n-tab-links { gap: 20px; }
    .n-btn svg { width: 16px; height: 16px; }
}

.n-cursor {
    background: #00a1d6;
    width: 0;
    height: 3px;
    transition: all .2s ease;
    position: absolute;
    bottom: -1px;
    left: 0;
}

.col-full {
    background: #fff;
    box-shadow: 0 0 0 1px #eee;
    border-radius: 4px;
    position: relative;
    display: flow-root;
    /* B站 video tab 单栏：.col-full = .content 宽（wrapper - 右栏 300 - gap 36） */
    width: calc(100% - var(--space-aside-width) - 36px);
}

.contribution-sidenav {
    position: relative;
    float: left;
    width: 240px;   /* B站 .upload-sidenav 240 */
    margin-right: -1px;
    font-size: 14px;
    color: #222;
    border-right: 1px solid #eee;
    box-sizing: border-box;
}

.contribution-list-container {
    position: relative;
    max-height: 420px;
    margin: 10px 0 20px;
    overflow: hidden;
}

ol, ul {
    list-style: none;
}

.contribution-item {
    position: relative;
    padding-left: 30px;
    transition: background-color .3s ease;
    white-space: nowrap;
    font-size: 0;
    overflow: hidden;
    cursor: pointer;
}

.contribution-item:hover {
    background-color: #f4f5f7;
}

.contribution-item.cur {
    background-color: #00a1d6;
}

.contribution-sidenav .text {
    display: inline-block;
    line-height: 44px;
    width: 100px;
    margin-right: 5px;
    font-size: 14px;
    vertical-align: middle;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.contribution-sidenav .num {
    display: inline-block;
    width: 32px;
    font-size: 12px;
    color: #99a2aa;
    vertical-align: middle;
    text-align: center;
    font-family: Arial;
}

.contribution-item.cur .num, .contribution-item.cur .text {
    color: #fff;
}

.main-content {
    float: left;
    width: 921px;
    padding: 20px;
    box-sizing: border-box;
    border-left: 1px solid #eee;
    min-height: 600px;
}

@media (min-width: 1420px) {
    .contribution-sidenav {
        width: 240px;   /* B站 .upload-sidenav 240 */
    }

    .contribution-item .text {
        width: 130px;
    }

    .main-content {
        width: calc(100% - 256px);   /* B站 网格 1388（col-full 1644 - nav 240 - gap 16） */
    }
}
</style>