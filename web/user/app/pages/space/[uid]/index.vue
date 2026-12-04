<template>
    <div class="space-home">
        <div class="col-1">
            <!-- 置顶视频 -->
            <div class="section text">
                <!-- 粉丝视角 / 新访客视角（B站 .radio-filter 常驻置顶区头部） -->
                <div class="radio-filter">
                    <span class="radio-filter__item" :class="{active: viewMode === 'fan'}" @click="viewMode = 'fan'">粉丝视角</span>
                    <span class="radio-filter__item" :class="{active: viewMode === 'visitor'}" @click="viewMode = 'visitor'">新访客视角</span>
                </div>
                <div v-if="viewMode === 'fan' && (pinnedVideo || isOwner)">
                <!-- B站 置顶区无“置顶视频”标题（.section-wrap__header 只有 .radio-filter）；
                     编辑/取消置顶按钮在大卡信息区底部（B站 本人视角可见） -->
                <div class="pinned-content" v-if="pinnedVideo">
                    <a :href="$biliSiteHref('www', `/video/${pinnedVideo.bvid || pinnedVideo.id}`)" target="_blank" class="pinned-cover">
                        <img v-if="pinnedVideo.coverUrl" :src="pinnedVideo.coverUrl" alt="">
                        <span class="pinned-length" v-if="pinnedVideo.duration">{{ pinnedVideo.duration }}</span>
                    </a>
                    <div class="pinned-info">
                        <a :href="$biliSiteHref('www', `/video/${pinnedVideo.bvid || pinnedVideo.id}`)" target="_blank" class="pinned-title">{{ pinnedVideo.title }}</a>
                        <div class="pinned-meta">
                            <span><i class="iconfont icon-bofangliang"></i>{{ handleNum(pinnedVideo.viewCount || 0) }}</span>
                            <span><i class="iconfont icon-pinglun"></i>{{ handleNum(pinnedVideo.commentCount || 0) }}</span>
                            <span>{{ pinnedVideo.date }}</span>
                        </div>
                        <div class="pinned-btns" v-if="isOwner">
                            <button class="pinned-btn primary" @click="openPinnedDialog">编辑置顶</button>
                            <button class="pinned-btn" @click="removePinned">取消置顶</button>
                        </div>
                    </div>
                </div>
                <div class="pinned-empty" v-else>
                        暂无置顶视频
                        <button class="pinned-btn primary" v-if="isOwner" @click="openPinnedDialog">设置置顶</button>
                    </div>
                </div>
            </div>
            <!-- 视频 -->
            <div class="section video">
                <h3 class="section-title">
                    <span class="t" @click="$biliSiteNavigate('space', `/${uid}/video`)">视频</span>
                    <span class="count">{{ videoCount }}</span>
                    <div class="section-actions">
                        <button v-if="videoList.length" class="play-all" @click="playAll"><i class="iconfont icon-bofangliang"></i>播放全部</button>
                        <span class="more" @click="$biliSiteNavigate('space', `/${uid}/video`)">查看更多<i class="iconfont icon-youjiantou"></i></span>
                    </div>
                    <div class="be-tab" v-if="videoCount > 1">
                        <ul class="be-tab-inner">
                            <li class="be-tab-item" :class="{'active': rule === 1}" @click="rule = 1">
                                <span>最新发布</span>
                            </li>
                            <li class="be-tab-item" :class="{'active': rule === 2}" @click="rule = 2">
                                <span>最多播放</span>
                            </li>
                            <li class="be-tab-item" :class="{'active': rule === 3}" @click="rule = 3">
                                <span>最多点赞</span>
                            </li>
                        </ul>
                        <div class="be-tab-cursor" :style="`transform: translateX(${63 * (rule - 1)}px); width: 48px;`"></div>
                    </div>
                </h3>
                <div class="video-content">
                    <div class="small-item" v-for="(item, index) in videoList.slice(0, 10)" :key="item.video.vid || index">
                        <a :href="$biliSiteHref('www', `/video/${item.video.bvid || item.video.vid}`)" target="_blank" class="cover">
                            <img v-if="item.video.coverUrl" :src="item.video.coverUrl" alt="">
                            <span v-if="item.video.duration" class="length">{{ handleDuration(item.video.duration) }}</span>
                        </a>
                        <a :href="$biliSiteHref('www', `/video/${item.video.bvid || item.video.vid}`)" target="_blank" class="title" :title="item.video.title">{{ item.video.title }}</a>
                        <div class="meta">
                            <span class="play" v-if="item.stats">
                                <svg t="1711216187515" class="icon" viewBox="0 0 1024 1024" version="1.1" xmlns="http://www.w3.org/2000/svg" p-id="4408" id="mx_n_1711216187515" width="14" height="14"><path d="M800 128H224C134.4 128 64 198.4 64 288v448c0 89.6 70.4 160 160 160h576c89.6 0 160-70.4 160-160V288c0-89.6-70.4-160-160-160z m96 608c0 54.4-41.6 96-96 96H224c-54.4 0-96-41.6-96-96V288c0-54.4 41.6-96 96-96h576c54.4 0 96 41.6 96 96v448z" p-id="4409"></path><path d="M684.8 483.2l-256-112c-22.4-9.6-44.8 6.4-44.8 28.8v224c0 22.4 22.4 38.4 44.8 28.8l256-112c25.6-9.6 25.6-48 0-57.6z" p-id="4410"></path></svg>
                                <span class="num">{{ handleNum(item.stats.play) }}</span>
                            </span>
                            <span class="time" v-if="item.stats">{{ handleDate(item.video.uploadDate) }}</span>
                        </div>
                    </div>
                </div>
            </div>
            <!-- 收藏夹 -->
            <div class="section fav">
                <h3 class="section-title">
                    <span class="t" @click="$biliSiteNavigate('space', `/${uid}/favlist`)">收藏夹</span>
                    <span class="count">{{ favList.length }}</span>
                    <span class="more" @click="$biliSiteNavigate('space', `/${uid}/favlist`)">查看更多<i class="iconfont icon-youjiantou"></i></span>
                </h3>
                <div class="fav-content">
                    <div v-for="item in visibleFavList.slice(0, 10)" :key="item.fid">
                        <div class="fav-item">
                        <div class="fav-covers" @click="$biliSiteNavigate('space', `/${uid}/favlist?fid=${item.fid}`)">
                                <img v-if="item.cover" :src="item.cover" alt="">
                            </div>
                            <span class="fav-count">{{ item.count }}</span>
                            <div class="m">
                                <span class="state">{{ item.visible === 1 ? '公开' : '私密' }}</span>
                                <a class="name" :title="item.title" @click="$biliSiteNavigate('space', `/${uid}/favlist?fid=${item.fid}`)">{{ item.title }}</a>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
            <!-- 点赞 -->
            <div class="section love" v-if="loveVideos.length">
                <h3 class="section-title">
                    <span class="t">最近点赞的视频</span>
                </h3>
                <div class="love-content">
                    <div class="small-item" v-for="(item, index) in loveVideos" :key="index">
                        <a :href="$biliSiteHref('www', `/video/${item.video.bvid || item.video.vid}`)" target="_blank" class="cover" v-if="item.video.status === 1">
                            <img :src="item.video.coverUrl" alt="">
                            <span class="length">{{ handleDuration(item.video.duration) }}</span>
                        </a>
                        <div class="disable-cover" v-else>
                            <p>视频已失效</p>
                            <div class="delete-from">{{ item.video.status === 3 ? '已被UP主删除' : '视频审核中' }}</div>
                        </div>
                        <a :href="$biliSiteHref('www', `/video/${item.video.bvid || item.video.vid}`)" target="_blank" class="title" :title="item.video.title" v-if="item.video.status === 1">{{ item.video.title }}</a>
                        <p class="title" v-else>已失效视频</p>
                        <div class="meta">
                            <span class="play" v-if="item.video.status === 1">
                                <svg t="1711216187515" class="icon" viewBox="0 0 1024 1024" version="1.1" xmlns="http://www.w3.org/2000/svg" p-id="4408" id="mx_n_1711216187515" width="14" height="14"><path d="M800 128H224C134.4 128 64 198.4 64 288v448c0 89.6 70.4 160 160 160h576c89.6 0 160-70.4 160-160V288c0-89.6-70.4-160-160-160z m96 608c0 54.4-41.6 96-96 96H224c-54.4 0-96-41.6-96-96V288c0-54.4 41.6-96 96-96h576c54.4 0 96 41.6 96 96v448z" p-id="4409"></path><path d="M684.8 483.2l-256-112c-22.4-9.6-44.8 6.4-44.8 28.8v224c0 22.4 22.4 38.4 44.8 28.8l256-112c25.6-9.6 25.6-48 0-57.6z" p-id="4410"></path></svg>
                                <span class="num">{{ handleNum(item.stats.play) }}</span>
                            </span>
                            <span class="danmu" v-if="item.video.status === 1">
                                <svg t="1711224902593" class="icon" viewBox="0 0 1024 1024" version="1.1" xmlns="http://www.w3.org/2000/svg" p-id="4273" width="14" height="14"><path d="M800 128H224C134.4 128 64 198.4 64 288v448c0 89.6 70.4 160 160 160h576c89.6 0 160-70.4 160-160V288c0-89.6-70.4-160-160-160z m96 608c0 54.4-41.6 96-96 96H224c-54.4 0-96-41.6-96-96V288c0-54.4 41.6-96 96-96h576c54.4 0 96 41.6 96 96v448z" p-id="4274"></path><path d="M240 384h64v64h-64zM368 384h384v64h-384zM432 576h352v64h-352zM304 576h64v64h-64z" p-id="4275"></path></svg>
                                <span class="num">{{ handleNum(item.stats.danmu) }}</span>
                            </span>
                        </div>
                    </div>
                </div>
            </div>
            <!-- 投币 -->
            <div class="section coin" v-if="coinVideos.length">
                <h3 class="section-title">
                    <span class="t">最近投币的视频</span>
                </h3>
                <div class="coin-content">
                    <div class="small-item" v-for="(item, index) in coinVideos" :key="index">
                        <a :href="$biliSiteHref('www', `/video/${item.video.bvid || item.video.vid}`)" target="_blank" class="cover" v-if="item.video.status === 1">
                            <img :src="item.video.coverUrl" alt="">
                            <span class="length">{{ handleDuration(item.video.duration) }}</span>
                        </a>
                        <div class="disable-cover" v-else>
                            <p>视频已失效</p>
                        </div>
                        <a :href="$biliSiteHref('www', `/video/${item.video.bvid || item.video.vid}`)" target="_blank" class="title" :title="item.video.title" v-if="item.video.status === 1">{{ item.video.title }}</a>
                        <p class="title" v-else>已失效视频</p>
                        <div class="meta">
                            <span class="play" v-if="item.video.status === 1">
                                <svg t="1711216187515" class="icon" viewBox="0 0 1024 1024" version="1.1" xmlns="http://www.w3.org/2000/svg" p-id="4408" id="mx_n_1711216187515" width="14" height="14"><path d="M800 128H224C134.4 128 64 198.4 64 288v448c0 89.6 70.4 160 160 160h576c89.6 0 160-70.4 160-160V288c0-89.6-70.4-160-160-160z m96 608c0 54.4-41.6 96-96 96H224c-54.4 0-96-41.6-96-96V288c0-54.4 41.6-96 96-96h576c54.4 0 96 41.6 96 96v448z" p-id="4409"></path><path d="M684.8 483.2l-256-112c-22.4-9.6-44.8 6.4-44.8 28.8v224c0 22.4 22.4 38.4 44.8 28.8l256-112c25.6-9.6 25.6-48 0-57.6z" p-id="4410"></path></svg>
                                <span class="num">{{ handleNum(item.stats.play) }}</span>
                            </span>
                            <span class="danmu" v-if="item.video.status === 1">
                                <svg t="1711224902593" class="icon" viewBox="0 0 1024 1024" version="1.1" xmlns="http://www.w3.org/2000/svg" p-id="4273" width="14" height="14"><path d="M800 128H224C134.4 128 64 198.4 64 288v448c0 89.6 70.4 160 160 160h576c89.6 0 160-70.4 160-160V288c0-89.6-70.4-160-160-160z m96 608c0 54.4-41.6 96-96 96H224c-54.4 0-96-41.6-96-96V288c0-54.4 41.6-96 96-96h576c54.4 0 96 41.6 96 96v448z" p-id="4274"></path><path d="M240 384h64v64h-64zM368 384h384v64h-384zM432 576h352v64h-352zM304 576h64v64h-64z" p-id="4275"></path></svg>
                                <span class="num">{{ handleNum(item.stats.danmu) }}</span>
                            </span>
                        </div>
                    </div>
                </div>
            </div>
        </div>
        <div class="col-2">
            <!-- 模仿 B站 右栏：认证 / 创作中心 / 公告 占位卡（文案不含 bilibili，用本站） -->
            <div class="section aside-card auth-card">
                <div class="auth-title">点此申请<b>本站认证</b>！</div>
                <div class="auth-desc">获得认证，享受多重认证福利！</div>
            </div>
            <div class="section aside-card creator-card">
                <a :href="$biliSiteHref('member', '/platform/home')" target="_blank" class="creator-title"><i class="iconfont icon-dianshi"></i> 创作中心<i class="iconfont icon-youjiantou"></i></a>
                <div class="creator-list">
                    <a class="creator-item" :href="$biliSiteHref('member', '/platform/upload/video/frame')" target="_blank"><i class="iconfont icon-shangchuan"></i><span>视频投稿</span></a>
                    <a class="creator-item" :href="$biliSiteHref('member', '/platform/upload-manager/manuscript')" target="_blank"><i class="iconfont icon-shipin"></i><span>稿件管理</span></a>
                </div>
                <div class="creator-promos">
                    <a :href="$biliSiteHref('member', '/platform/data-up')" target="_blank">创作激励</a>
                    <a :href="$biliSiteHref('member', '/platform/home')" target="_blank">创作活动</a>
                </div>
            </div>
            <div class="section aside-card notice-card">
                <div class="notice-title">公告</div>
                <div class="notice-content">这里什么都没有</div>
            </div>
            <div class="section user-info">
                <p class="user-info-title">
                    <span class="info-title">个人资料</span>
                    <a :href="$biliSiteHref('account', '/account/info')" target="_blank" v-if="uid === this.$store.state.user.uid">
                        <span class="change-info-btn">修改资料</span>
                    </a>
                </p>
                <div class="info-content">
                    <div class="info-personal">
                        <div class="info-wrap">
                            <span class="info-command">UID</span>
                            <span class="info-value">{{ uid }}</span>
                        </div>
                        <div class="info-wrap" v-if="userProfile">
                            <span class="info-command">签名</span>
                            <span class="info-value">{{ userProfile.description || '这个人很懒，什么都没写' }}</span>
                        </div>
                        <div class="info-wrap" v-if="userProfile && (userProfile.gender === 0 || userProfile.gender === 1)">
                            <span class="info-command">性别</span>
                            <span class="info-value">{{ userProfile.gender === 1 ? '男' : (userProfile.gender === 0 ? '保密' : '女') }}</span>
                        </div>
                        <div class="info-wrap" v-if="userProfile && userProfile.exp">
                            <span class="info-command">等级</span>
                            <span class="info-value">Lv{{ handleLevel(userProfile.exp) }}</span>
                        </div>
                        <div class="info-wrap" v-if="userProfile && userProfile.birthdate">
                            <span class="info-command">生日</span>
                            <span class="info-value">{{ formatDate(userProfile.birthdate) }}</span>
                        </div>
                        <div class="info-wrap tags-wrap" v-if="userProfile && userProfile.tags && userProfile.tags.length > 0">
                            <span class="info-command">标签</span>
                            <span class="info-tags">
                                <span class="tag" v-for="(tag, tIdx) in userProfile.tags" :key="tIdx">{{ tag }}</span>
                            </span>
                        </div>
                    </div>
                </div>
            </div>
        </div>
        <!-- 设置置顶视频对话框 -->
        <el-dialog v-model="showPinnedDialog" title="设置置顶视频" width="640px" :close-on-click-modal="false">
            <div class="pinned-select-wrap">
                <div class="pinned-select-list" v-loading="pinnedLoading">
                    <div
                        v-for="item in videoList"
                        :key="item.video.vid"
                        class="pinned-select-item"
                        :class="{'active': pendingPinnedId === Number(item.video.vid)}"
                        @click="selectPinnedItem(item)"
                    >
                        <div class="pinned-select-cover">
                            <img v-if="item.video.coverUrl" :src="item.video.coverUrl" alt="">
                            <span class="pinned-select-length" v-if="item.video.duration">{{ handleDuration(item.video.duration) }}</span>
                            <span class="pinned-select-check" v-if="pendingPinnedId === Number(item.video.vid)">✓</span>
                        </div>
                        <p class="pinned-select-title">{{ item.video.title }}</p>
                        <p class="pinned-select-meta">{{ handleNum(item.stats ? item.stats.play : 0) }}播放 · {{ handleDate(item.video.uploadDate) }}</p>
                    </div>
                </div>
            </div>
            <template #footer>
                <el-button v-if="pinnedVideo" @click="removePinned">取消置顶</el-button>
                <el-button @click="showPinnedDialog = false">取消</el-button>
                <el-button type="primary" :loading="pinnedSaving" :disabled="pendingPinnedId === null" @click="savePinned">确定</el-button>
            </template>
        </el-dialog>
    </div>
</template>

<script lang="ts">
import { hasAuthSession } from "@/utils/auth.ts"
import { handleTime, handleNum, handleDate } from '@/shared/utils/utils';

export default {
    name: "SpaceHome",
    data() {
        return {
            rule: 1,    // 视频列表排序方式
            videoList: [],  // 用户投稿视频列表
            videoCount: 0,  // 用户视频投稿数量
            favList: [],    // 用户收藏夹列表
            loveVideos: [], // 用户最近点赞视频列表
            coinVideos: [], // 用户最近投币视频列表
            pinnedVideo: null,  // 置顶视频
            showPinnedDialog: false,  // 设置置顶对话框
            viewMode: 'fan',  // 粉丝视角 / 新访客视角（B站 .radio-filter）
            pinnedLoading: false,  // 选择列表加载
            pinnedSaving: false,  // 保存中
            pendingPinnedId: null,  // 对话框里勾选的待置顶视频 id
            userProfile: null,  // 用户完整资料（签名/性别/标签等）
        }
    },
    computed: {
        // 空间主人的uid
        uid() {
            return Number(this.$route.params.uid);
        },
        visibleFavList() {
            return this.favList.filter(item => item.visible === 1 || item.uid === this.$store.state.user.uid);
        },
        // 是否是本人空间（本人可设置置顶）
        isOwner() {
            return this.$store.state.user.uid === this.uid;
        }
    },
    methods: {
        playAll() {
            const video = this.videoList[0]?.video;
            if (video) this.$biliSiteNavigate('www', `/video/${video.bvid || video.vid}`, '_blank');
        },
        // 获取用户的投稿视频
        async getVideoList() {
            const res = await this.$get("/video/user-works", {
                params: {
                    uid: this.uid,
                    rule: this.rule,
                    page: 1,
                    quantity: 20
                }
            });
            if (!res.data) return;
            this.videoCount = res.data.data.count;
            this.videoList = res.data.data.list;
            // console.log(this.videoList)
        },

        // 获取用户收藏夹
        async getFavList() {
            let res;
            if (!hasAuthSession()) {
                res = await this.$get("/favorite/get-all/visitor", {
                    params: { uid: this.uid },
                });
            } else {
                res = await this.$get("/favorite/get-all/user", {
                    params: { uid: this.uid }
                });
            }
            if (!res.data || !res.data.data) return;
            // 将默认置顶
            const defaultFav = res.data.data.find((item: any) => item.type === 1);
            const list = res.data.data.filter((item: any) => item.type !== 1);
            if (defaultFav) list.unshift(defaultFav);
            this.favList = list;
            // console.log(this.favList)
        },

        // 获取用户最近点赞的视频（仅登录后请求，未登录不发起避免 401）
        async getLoveVideos() {
            if (!hasAuthSession()) return;
            const config: any = {
                params: {
                    uid: this.uid,
                    offset: 0,
                    quantity: 20
                }
            };
            const res = await this.$get("/video/user-love", config);
            if (!res.data) return;
            this.loveVideos = res.data.data;
            // console.log(this.loveVideos)
        },

        // 获取用户最近投币的视频（仅登录后请求）
        async getCoinVideos() {
            if (!hasAuthSession()) return;
            const config: any = {
                params: {
                    uid: this.uid,
                    quantity: 20
                }
            };
            const res = await this.$get("/video/user-coins", config);
            if (!res.data) return;
            this.coinVideos = Array.isArray(res.data.data) ? res.data.data : [];
            // console.log(this.coinVideos)
        },

        // 获取置顶视频（访客也可看）
        async getPinnedVideo() {
            const res = await this.$get("/user/pinned-video", { params: { uid: this.uid } });
            if (res.data && res.data.code === 200) {
                this.pinnedVideo = res.data.data;
            }
        },

        // 打开设置置顶对话框
        openPinnedDialog() {
            if (this.videoList.length === 0) {
                this.$message.warning('暂无可选的视频');
                return;
            }
            // 默认选中当前已置顶的视频
            this.pendingPinnedId = this.pinnedVideo ? Number(this.pinnedVideo.id) : null;
            this.showPinnedDialog = true;
        },

        // 选择新置顶视频
        selectPinned(video) {
            this.pinnedVideo = video;
        },

        // 在对话框里勾选待置顶视频
        selectPinnedItem(item) {
            const vid = Number(item.video.vid);
            // 再点一次已选中的则取消选择
            this.pendingPinnedId = this.pendingPinnedId === vid ? null : vid;
        },

        // 保存置顶
        async savePinned() {
            if (!this.pendingPinnedId) return;
            this.pinnedSaving = true;
            try {
                const res: any = await this.$post('/user/pinned-video', { videoId: this.pendingPinnedId });
                if (res.data && res.data.code === 200) {
                    this.$message.success('置顶成功');
                    this.showPinnedDialog = false;
                    this.getPinnedVideo();
                } else {
                    this.$message.error('置顶失败');
                }
            } catch (e) {
                this.$message.error('置顶失败');
            } finally {
                this.pinnedSaving = false;
            }
        },

        // 取消置顶
        async removePinned() {
            try {
                const res: any = await this.$delete('/user/pinned-video');
                if (res.data && res.data.code === 200) {
                    this.pinnedVideo = null;
                    this.pendingPinnedId = null;
                    this.showPinnedDialog = false;
                    this.$message.success('已取消置顶');
                } else {
                    this.$message.error('取消置顶失败');
                }
            } catch (e) {
                this.$message.error('取消置顶失败');
            }
        },


        // 处理播放时长
        handleDuration(time) {
            return handleTime(time);
        },

        // 获取用户完整资料（签名/性别/生日/标签等）
        async getUserProfile() {
            const res = await this.$get("/user/info/get-one", {
                params: { uid: this.uid }
            });
            if (res.data && res.data.data) {
                this.userProfile = res.data.data;
            }
        },

        // 处理大于一万的数字
        handleNum(number) {
            return handleNum(number);
        },

        // 计算用户等级
        handleLevel(exp) {
            if (!exp) return 1;
            if (exp < 50) return 0;
            if (exp < 200) return 1;
            if (exp < 1500) return 2;
            if (exp < 4500) return 3;
            if (exp < 10800) return 4;
            if (exp < 28800) return 5;
            return 6;
        },

        // 格式化日期 YYYY-MM-DD
        formatDate(date) {
            if (!date) return '';
            const m = String(date).match(/^(\d{4}-\d{2}-\d{2})/);
            if (m) return m[1];
            const d = new Date(date);
            if (isNaN(d.getTime())) return date;
            const y = d.getFullYear();
            const mo = String(d.getMonth() + 1).padStart(2, '0');
            const day = String(d.getDate()).padStart(2, '0');
            return `${y}-${mo}-${day}`;
        },

        // 处理投稿时间
        handleDate(date) {
            return handleDate(date);
        },
    },
    mounted() {
        this.getVideoList();
        this.getFavList();
        this.getLoveVideos();
        this.getCoinVideos();
        this.getPinnedVideo();
        this.getUserProfile();
    },
    watch: {
        "rule"() {
            const item = {
                video: {title: ''},
                user: {},
            }
            this.videoList.forEach((el, index) => this.videoList[index] = item);
            this.getVideoList();
        }
    }
}
</script>

<style scoped>
ol, ul {
    list-style: none;
}

.space-home * {
    box-sizing: initial;
}

.space-home {
    --space-columns: 4;
    display: grid;
    grid-template-columns: minmax(0, 1fr) var(--space-aside-width);
    gap: 36px;
}

.col-1 {
    background: transparent;   /* B站 .content 无白卡容器：卡直接网格贴边 */
    border: none;
    border-radius: 0;
    box-sizing: border-box;
    min-width: 0;
    padding: 0;
}

.section {
    border-bottom: 1px solid #e3e5e7;
    padding-bottom: 24px;
    margin-bottom: 24px;
    position: relative;
}

.section-title {
    color: var(--text1);
    display: flex;
    align-items: center;
    height: 34px;
    margin-bottom: 16px;
    font-size: 24px;
    font-weight: 500;
    line-height: 24px;
    position: relative;
}

.section-title .t {
    display: inline-block;
    vertical-align: middle;
    transition: color .2s ease, background-color .2s ease;
}

.video .t:hover, .article .t:hover, .fav .t:hover {
    cursor: pointer;
    color: var(--brand_pink);
}

.section .count {
    color: #61666d;
    font-size: 14px;
    font-weight: 400;
    line-height: 20px;
    margin-left: 8px;
}

.section .count::before {
    content: '·';
    margin-right: 4px;
}

.section .more, .play-all {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 4px;
    border: 1px solid #c9ccd0;
    border-radius: 6px;
    background: #fff;
    color: #18191c;
    font-size: 12px;
    font-weight: 400;
    height: 30px;
    line-height: 28px;
    padding: 0 10px;
    cursor: pointer;
    box-sizing: border-box;
}

.section-title > .more, .section-actions {
    margin-left: auto;
}

.section-actions {
    order: 2;
    display: flex;
    align-items: center;
    gap: 12px;
}

.more .icon-youjiantou {
    font-size: 12px;
}

.section .more:hover {
    border-color: var(--Pi4);
    color: var(--Pi4);
}

.be-tab, .be-tab-item {
    position: relative;
    font-family: PingFang SC, Helvetica Neue, Microsoft YaHei, sans-serif;
}

.video .be-tab {
    order: 1;
    display: flex;
    flex: none;
    line-height: 18px;
    margin-left: 36px;
}

.be-tab-item {
    float: left;
    font-size: 14px;
    margin-right: 20px;
    line-height: 28px;
    vertical-align: top;
    cursor: pointer;
}

.video .be-tab-item {
    padding: 0 15px;
    margin-right: 12px;
    font-size: 14px;
    line-height: 34px;
    background: #f6f7f8;
    border-radius: 6px;
}

.video .be-tab-item.active {
    color: #fff;
    background: #00aeec;
}

.be-tab-cursor {
    display: none;
    left: 0;
    border-bottom: 1px solid var(--brand_pink);
    transform: translateX(0);
    transition: width .2s ease, transform .2s ease;
}

.be-tab-cursor, .be-tab-cursor:after {
    position: absolute;
    bottom: 0;
    height: 0;
    width: 0;
}

.be-tab-cursor:after {
    content: "";
    left: 50%;
    transform: translateX(-50%);
    border-bottom: 3px solid var(--brand_pink);
    border-top: 0;
    border-left: 3px solid transparent;
    border-right: 3px solid transparent;
}

.video-content, .fav-content, .love-content, .coin-content {
    display: grid;
    grid-template-columns: repeat(var(--space-columns), minmax(0, 1fr));
    gap: 20px 16px;
    font-family: PingFang SC, Helvetica Neue, Microsoft YaHei, sans-serif;
}

.small-item {
    display: block;
    min-width: 0;
    position: relative;
}

.small-item .cover {
    background: url('@/assets/site/img/bilibili/video-placeholder.png') center / cover;
    border-radius: 6px;
    display: block;
    width: 100%;
    aspect-ratio: 16 / 9;
    overflow: hidden;
    position: relative;
}

.cover img {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
}

.small-item .length {
    background: rgba(0, 0, 0, .5);
    color: #fff;
    line-height: 18px;
    font-size: 12px;
    padding: 0 4px;
    position: absolute;
    z-index: 5;
    transition: background .2s ease;
    right: 4px;
    bottom: 6px;
    border-radius: 2px;
}

.small-item .title {
    display: block;
    line-height: 18px;
    height: 36px;
    margin-top: 10px;
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    overflow: hidden;
    text-overflow: ellipsis;
    word-break: break-word;
    line-break: anywhere;
    font-size: 13px;
    font-weight: 500;
}

.small-item .meta {
    color: #999;
    white-space: nowrap;
    font-size: 0;
    margin-top: 4px;
    height: 16px;
    line-height: 16px;
    display: -ms-flexbox;
    display: flex;
    -ms-flex-align: center;
    align-items: center;
}

.small-item .meta>span {
    display: inline-block;
    white-space: nowrap;
    height: 16px;
    line-height: 18px;
    font-size: 12px;
    overflow: hidden;
}

.small-item .meta>span:first-child {
    width: 92px;
}

.small-item .meta .play, .small-item .meta .time, .small-item .meta .danmu {
    display: -ms-inline-flexbox;
    display: inline-flex;
    -ms-flex-align: center;
    align-items: center;
}

.small-item .meta .num {
    margin-left: 3px;
}

.small-item .meta svg {
    fill: #999;
}

.fav-item {
    position: relative;
    min-width: 0;
    padding-top: 16px;
}

.fav-covers {
    border-radius: 6px;
    display: block;
    width: 100%;
    aspect-ratio: 16 / 9;
    margin-bottom: 8px;
    box-shadow: 0 -7px 0 -2px #e3e5e7, 0 -14px 0 -5px #f1f2f3;
    overflow: hidden;
    position: relative;
    background: url('@/assets/site/img/bilibili/video-placeholder.png') 50%;
    background-size: cover;
    cursor: pointer;
}

.fav-covers img {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
}

.fav-count {
    position: absolute;
    top: 24px;
    right: 8px;
    font-size: 12px;
    min-width: 12px;
    padding: 0 9px;
    line-height: 18px;
    text-align: center;
    font-family: Arial;
    color: #fff;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    background: rgba(0, 0, 0, .5);
    border-radius: 9px;
}

.fav-item .state {
    color: #99a2aa;
    display: block;
    order: 1;
    font-size: 12px;
    line-height: 16px;
}

.fav-item .m {
    display: flex;
    flex-direction: column;
    gap: 4px;
}

.fav-item .name {
    display: block;
    font-size: 14px;
    line-height: 20px;
    width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    cursor: pointer;
}

/* 置顶视频样式（UI 对齐原版，要素对齐 next-old） */
.section-title .more:hover {
    color: var(--brand_pink);
    border-color: var(--brand_pink);
}
/* 粉丝视角 / 新访客视角（B站 .radio-filter 198×34，置顶区头部） */
.radio-filter {
    display: flex;
    height: 34px;
    margin-bottom: 16px;   /* B站 radio y294 + 34 → top-video y344（gap 16） */
}
.radio-filter__item {
    height: 34px;
    line-height: 34px;
    padding: 0 15px;
    border-radius: 6px;
    font-size: 14px;
    color: #61666d;
    cursor: pointer;
    user-select: none;
    box-sizing: border-box;
}
.radio-filter__item + .radio-filter__item {
    margin-left: 12px;
    background: #f6f7f8;
}
.radio-filter__item.active {
    background: #00aeeC;
    color: #fff;
}
.pinned-empty {
    color: #9499a0;
    font-size: 14px;
    line-height: 22px;
    padding-bottom: 17px;
    display: flex;   /* 文字 + 设置置顶按钮纵向排列 */
    flex-direction: column;
    gap: 12px;
}
.pinned-content {
    display: flex;   /* B站 .top-video：封面 + info 并列，高度由封面决定 */
    padding-bottom: 0;
    align-items: flex-start;
}
.pinned-cover {
    display: block;   /* <a> 默认 inline，inline 元素 width/height 无效 */
    position: relative;
    flex: 0 0 31.87%;   /* B站 封面 = 内容区 × 31.87%（524/1644、403/1265 同值） */
    aspect-ratio: 16 / 9;   /* B站 524×295 / 403×223 同比例 */
    border-radius: 4px;
    overflow: hidden;
    flex-shrink: 0;
    background: url('@/assets/site/img/bilibili/video-placeholder.png') 50%;
    background-size: cover;
}
.pinned-cover img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    transition: transform .2s ease;
}
.pinned-content:hover .pinned-cover img {
    transform: scale(1.06);
}
.pinned-badge {
    position: absolute;
    top: 6px;
    left: 6px;
    z-index: 5;
    background: var(--brand_pink);
    color: #fff;
    font-size: 12px;
    line-height: 18px;
    padding: 0 6px;
    border-radius: 2px;
}
.pinned-length {
    position: absolute;
    right: 4px;
    bottom: 4px;
    z-index: 5;
    background: rgba(0, 0, 0, .5);
    color: #fff;
    font-size: 12px;
    line-height: 18px;
    padding: 0 4px;
    border-radius: 2px;
}
.pinned-info {
    flex: 1;
    overflow: hidden;
    box-sizing: border-box;
    padding-left: 12px;   /* B站 .top-video__info 1120，标题 x=info+12（宽 1108） */
    display: flex;
    flex-direction: column;
    align-self: stretch;
}
/* 编辑置顶 / 取消置顶（B站 本人视角，位于大卡信息区底部；默认隐藏，hover 大卡才显示） */
.pinned-btns {
    margin-top: auto;
    padding-bottom: 6px;
    display: flex;
    gap: 12px;
    visibility: hidden;   /* 保留占位，避免按钮出现时信息区布局跳动 */
}
.pinned-content:hover .pinned-btns {
    visibility: visible;
}
.pinned-btn {
    height: 40px;
    padding: 0 20px;
    border-radius: 4px;
    font-size: 14px;
    line-height: 38px;
    border: 1px solid #c9ccd0;
    background: #fff;
    color: #61666d;
    cursor: pointer;
}
.pinned-btn.primary {
    background: #00a1d6;
    border-color: #00a1d6;
    color: #fff;
}
.pinned-title {
    font-size: 16px;
    color: var(--text1);
    line-height: 28px;   /* B站 .top-video__title h28 */
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}
.pinned-title:hover {
    color: var(--brand_pink);
}
.pinned-meta {
    color: #99a2aa;
    font-size: 12px;
    line-height: 17px;
    margin-top: 16px;   /* B站 统计行 y=封面顶+44（标题 h28 + 16） */
    display: flex;
    gap: 16px;
}
.pinned-meta span {
    display: inline-flex;
    align-items: center;
    gap: 3px;
}
.pinned-meta .iconfont {
    font-size: 13px;
}
/* 设置置顶对话框：三列网格 + 选中态 */
.pinned-select-wrap {
    max-height: 420px;
    overflow-y: auto;
}
.pinned-select-list {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 12px;
}
.pinned-select-item {
    padding: 6px;
    border: 1px solid transparent;
    border-radius: 4px;
    cursor: pointer;
    transition: border-color .2s ease, background-color .2s ease;
}
.pinned-select-item:hover {
    background: #f4f5f7;
}
.pinned-select-item.active {
    border-color: var(--brand_pink);
    background: #eaf6fc;
}
.pinned-select-cover {
    position: relative;
    width: 100%;
    aspect-ratio: 16 / 9;
    border-radius: 2px;
    overflow: hidden;
    background: url('@/assets/site/img/bilibili/video-placeholder.png') 50%;
    background-size: cover;
}
.pinned-select-cover img {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
}
.pinned-select-length {
    position: absolute;
    right: 4px;
    bottom: 4px;
    background: rgba(0, 0, 0, .5);
    color: #fff;
    font-size: 12px;
    line-height: 18px;
    padding: 0 4px;
    border-radius: 2px;
}
.pinned-select-check {
    position: absolute;
    top: 4px;
    right: 4px;
    width: 18px;
    height: 18px;
    border-radius: 50%;
    background: var(--brand_pink);
    color: #fff;
    font-size: 12px;
    line-height: 18px;
    text-align: center;
}
.pinned-select-title {
    font-size: 12px;
    color: var(--text1);
    line-height: 18px;
    margin-top: 6px;
    height: 36px;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
    word-break: break-all;
}
.pinned-select-meta {
    font-size: 12px;
    color: #99a2aa;
    margin-top: 2px;
}

.at-pinned-placeholder { color: transparent; }

.col-2 {
    min-width: 0;
}

.col-2 .section {
    background: #f6f7f8;
    border: 0;
    border-radius: 4px;
    padding: 20px 16px 24px;
    margin-bottom: 10px;
}

/* 模仿 B站 右栏占位卡（认证/创作中心/公告） */
.aside-card .auth-title {
    color: #61666d;
    font-size: 16px;
    font-weight: 500;
    line-height: 24px;
    text-align: center;
}
.aside-card .auth-title b {
    font-weight: 700;
}
.aside-card .auth-desc {
    color: #99a2aa;
    font-size: 13px;
    line-height: 20px;
    margin-top: 0;
    text-align: center;
}
.col-2 .creator-card {
    min-height: 178px;
    box-sizing: border-box;
}

.creator-promos {
    display: flex;
    gap: 12px;
    margin-top: 16px;
}

.creator-promos a {
    flex: 1;
    min-width: 0;
    height: 32px;
    line-height: 32px;
    text-align: center;
    border-radius: 4px;
    background: #51338c;
    color: #fff;
    font-size: 12px;
}

.creator-promos a + a {
    background: #eee7ff;
    color: #9461d6;
}

.creator-card .creator-title {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    color: #00aeec;
    font-size: 16px;
    line-height: 24px;
}
.creator-list {
    margin-top: 16px;
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px;
}
.creator-item {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 4px;
    padding: 6px 0;
    border: 1px solid #c9ccd0;
    border-radius: 4px;
    color: var(--text1);
    font-size: 14px;
    cursor: pointer;
    white-space: nowrap;
    transition: color .2s ease;
}

.creator-item:hover {
    color: var(--brand_pink);
}
.creator-item .iconfont {
    color: #c6cbd1;
    font-size: 12px;
}
.notice-card .notice-title {
    color: var(--text1);
    font-size: 16px;
    line-height: 24px;
}
.notice-card .notice-content {
    color: #99a2aa;
    font-size: 13px;
    line-height: 20px;
    margin-top: 8px;
    min-height: 150px;
}

.user-info .user-info-title {
    display: -ms-flexbox;
    display: flex;
    -ms-flex-pack: justify;
    justify-content: space-between;
    box-sizing: border-box;
    margin-bottom: 16px;
}

.info-title {
    line-height: 23px;
    font-size: 16px;
    color: #18191c;
    font-weight: 500;
}

.change-info-btn {
    display: inline-block;
    width: 56px;
    height: 22px;
    color: #9499a0;
    border: .5px solid #c0c9d4;
    text-align: center;
    font-size: 12px;
    line-height: 22px;
    border-radius: 4px;
    font-family: Microsoft YaHei;
}

.info-personal {
    display: -ms-flexbox;
    display: flex;
    -ms-flex-pack: justify;
    justify-content: space-between;
    -ms-flex-wrap: wrap;
    flex-wrap: wrap;
    width: 100%;
    gap: 12px;
}

.info-wrap {
    -ms-flex-negative: 0;
    flex-shrink: 0;
    display: flex;
    min-width: 0;
    width: calc(50% - 6px);
    margin: 0;
    white-space: nowrap;
}

.info-wrap:nth-child(-n+2) {
    width: 100%;
}

.info-command {
    display: inline-block;
    min-width: 24px;
    font-size: 12px;
    font-family: Microsoft YaHei;
    line-height: 16px;
    color: #9499a0;
    margin-right: 6px;
}

.info-value {
    color: #6d757a;
    font-family: Microsoft YaHei;
    font-size: 12px;
    line-height: 16px;
    padding-right: 6px;
    max-width: 260px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    vertical-align: top;
}

.info-wrap.tags-wrap {
    width: 100%;
}

.info-tags {
    display: inline-block;
    vertical-align: top;
}

.info-tags .tag {
    display: inline-block;
    margin: 0 6px 6px 0;
    padding: 1px 8px;
    border-radius: 2px;
    background: #f4f5f7;
    border: 1px solid #e5e9ef;
    color: #61666d;
    font-size: 12px;
    line-height: 18px;
    font-family: Microsoft YaHei;
}

@media (min-width: 1340px) {
    .space-home { --space-columns: 5; }
}
</style>
