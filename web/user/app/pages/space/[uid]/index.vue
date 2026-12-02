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
                    <a :href="`/video/${pinnedVideo.bvid || pinnedVideo.id}`" target="_blank" class="pinned-cover">
                        <img v-if="pinnedVideo.coverUrl" :src="pinnedVideo.coverUrl" alt="">
                        <span class="pinned-badge">置顶</span>
                        <span class="pinned-length" v-if="pinnedVideo.duration">{{ pinnedVideo.duration }}</span>
                    </a>
                    <div class="pinned-info">
                        <a :href="`/video/${pinnedVideo.bvid || pinnedVideo.id}`" target="_blank" class="pinned-title">{{ pinnedVideo.title }}</a>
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
                    <span class="t" @click="$router.push(`/space/${uid}/video`)">{{ this.$store.state.user.uid === uid ? '我' : 'TA' }}的视频</span>
                    <span class="count">{{ videoCount }}</span>
                    <span class="more" @click="$router.push(`/space/${uid}/video`)">更多<i class="iconfont icon-youjiantou"></i></span>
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
                    <div class="small-item" v-for="(item, index) in videoList" :key="index">
                        <a :href="`/video/${item.video.bvid || item.video.vid}`" target="_blank" class="cover">
                            <img v-if="item.video.coverUrl" :src="item.video.coverUrl" alt="">
                            <span v-if="item.video.duration" class="length">{{ handleDuration(item.video.duration) }}</span>
                        </a>
                        <a :href="`/video/${item.video.bvid || item.video.vid}`" target="_blank" class="title" :title="item.video.title">{{ item.video.title }}</a>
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
            <!-- 专栏 -->
            <div class="section article">
                <h3 class="section-title">
                    <span class="t" @click="$router.push(`/space/${uid}/article`)">{{ this.$store.state.user.uid === uid ? '我' : 'TA' }}的专栏</span>
                    <span class="count">{{ 0 }}</span>
                </h3>
                <div class="article-content">
                    
                </div>
            </div>
            <!-- 收藏夹 -->
            <div class="section fav">
                <h3 class="section-title">
                    <span class="t" @click="$router.push(`/space/${uid}/favlist`)">{{ this.$store.state.user.uid === uid ? '我' : 'TA' }}的收藏夹</span>
                    <span class="count">{{ favList.length }}</span>
                    <span class="more" @click="$router.push(`/space/${uid}/favlist`)">更多<i class="iconfont icon-youjiantou"></i></span>
                </h3>
                <div class="fav-content">
                    <div v-for="(item, index) in favList" :key="index">
                        <div class="fav-item" v-if="item.visible === 1 || item.uid === this.$store.state.user.uid">
                            <div class="fav-covers" @click="$router.push(`/space/${uid}/favlist?fid=${item.fid}`)">
                                <img v-if="item.cover" :src="item.cover" alt="">
                            </div>
                            <span class="fav-count">{{ item.count }}</span>
                            <div class="m">
                                <span class="state">{{ item.visible === 1 ? '公开' : '私密' }}</span>
                                <a class="name" :title="item.title" @click="$router.push(`/space/${uid}/favlist?fid=${item.fid}`)">{{ item.title }}</a>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
            <!-- 点赞 -->
            <div class="section love">
                <h3 class="section-title">
                    <span class="t">最近点赞的视频</span>
                </h3>
                <div class="love-content">
                    <div class="small-item" v-for="(item, index) in loveVideos" :key="index">
                        <a :href="`/video/${item.video.bvid || item.video.vid}`" target="_blank" class="cover" v-if="item.video.status === 1">
                            <img :src="item.video.coverUrl" alt="">
                            <span class="length">{{ handleDuration(item.video.duration) }}</span>
                        </a>
                        <div class="disable-cover" v-else>
                            <p>视频已失效</p>
                            <div class="delete-from">{{ item.video.status === 3 ? '已被UP主删除' : '视频审核中' }}</div>
                        </div>
                        <a :href="`/video/${item.video.bvid || item.video.vid}`" target="_blank" class="title" :title="item.video.title" v-if="item.video.status === 1">{{ item.video.title }}</a>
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
            <div class="section coin">
                <h3 class="section-title">
                    <span class="t">最近投币的视频</span>
                </h3>
                <div class="coin-content">
                    <div class="small-item" v-for="(item, index) in coinVideos" :key="index">
                        <a :href="`/video/${item.video.bvid || item.video.vid}`" target="_blank" class="cover" v-if="item.video.status === 1">
                            <img :src="item.video.coverUrl" alt="">
                            <span class="length">{{ handleDuration(item.video.duration) }}</span>
                        </a>
                        <div class="disable-cover" v-else>
                            <p>视频已失效</p>
                        </div>
                        <a :href="`/video/${item.video.bvid || item.video.vid}`" target="_blank" class="title" :title="item.video.title" v-if="item.video.status === 1">{{ item.video.title }}</a>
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
                <div class="creator-title">创作中心</div>
                <div class="creator-list">
                    <div class="creator-item"><span>视频投稿</span><i class="iconfont icon-youjiantou"></i></div>
                    <div class="creator-item"><span>投稿管理</span><i class="iconfont icon-youjiantou"></i></div>
                </div>
            </div>
            <div class="section aside-card notice-card">
                <div class="notice-title">公告</div>
                <div class="notice-content">这里什么都没有</div>
            </div>
            <div class="section user-info">
                <p class="user-info-title">
                    <span class="info-title">个人资料</span>
                    <a href="/account-center/info" target="_blank" v-if="uid === this.$store.state.user.uid">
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
        // 是否是本人空间（本人可设置置顶）
        isOwner() {
            return this.$store.state.user.uid === this.uid;
        }
    },
    methods: {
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

.col-1 {
    background: transparent;   /* B站 .content 无白卡容器：卡直接网格贴边 */
    border: none;
    border-radius: 0;
    box-sizing: border-box;
    float: left;
    padding: 0;
    /* 对齐 B站 空间页：左栏 = .content 宽（wrapper - 右栏 gap 36 - col-2 300） */
    width: calc(100% - 336px);
}

.section {
    border-bottom: none;   /* B站 现代空间页各区块无分隔线 */
    margin-bottom: 30px;
    position: relative;
}

.section-title {
    color: var(--text1);
    font-size: 20px;
    font-weight: 400;
    line-height: 33px;
    padding: 0 0 15px;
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
    background: #f6fafb;
    border: 1px solid #ddd;
    border-radius: 3px;
    color: #777;
    display: inline-block;
    font-size: 12px;
    line-height: 18px;
    height: 18px;
    margin-left: 11px;
    padding: 0 5px;
    position: relative;
    vertical-align: middle;
}

.section .count:before {
    background-position: -215px -340px;
    content: "";
    display: block;
    left: -7px;
    top: -3px;
    height: 22px;
    width: 10px;
}

.section .count:before {
    background-image: url('@/assets/site/img/bilibili/icons1.png');
    position: absolute;
}

.section .more {
    border: 1px solid #b8c0cc;
    border-radius: 4px;
    color: #6d757a;
    font-size: 12px;
    line-height: 22px;
    transition: border .2s ease;
    padding: 0 6px 0 10px;
    top: 6px;
    right: 0;
    position: absolute;
    cursor: pointer;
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
    display: inline-block;
    line-height: 18px;
    vertical-align: middle;
    margin-left: 10px;
}

.be-tab-item {
    float: left;
    font-size: 14px;
    margin-right: 20px;
    line-height: 28px;
    vertical-align: top;
    cursor: pointer;
}

.be-tab-item.active {
    color: var(--brand_pink);
}

.video .be-tab-item {
    padding: 0 0 3px;
    margin-right: 15px;
    font-size: 12px;
}

.be-tab-cursor {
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

.video-content {
    max-height: 935px;
    overflow: hidden;
    font-family: PingFang SC, Helvetica Neue, Microsoft YaHei, sans-serif;
}

.fav-content {
    max-height: 430px;
    overflow: hidden;
    font-family: PingFang SC, Helvetica Neue, Microsoft YaHei, sans-serif;
}

.love-content, .coin-content {
    max-height: 380px;
    overflow: hidden;
    font-family: PingFang SC, Helvetica Neue, Microsoft YaHei, sans-serif;
}

.small-item {
    display: block;
    float: left;
    width: 316px;   /* 对齐 B站 投稿卡 316（content 1644 → 5 列 gap 16） */
    position: relative;
    margin: 0 16px 20px 0;
    padding: 0;
}

.video-content .small-item:nth-child(5n+1), .love-content .small-item:nth-child(5n+1), .coin-content .small-item:nth-child(5n+1) {
    margin-left: 0;
}

.video-content .small-item:nth-child(5n+5), .love-content .small-item:nth-child(5n+5), .coin-content .small-item:nth-child(5n+5) {
    margin-right: 0;
}

.small-item .cover {
    background: url('@/assets/site/img/bilibili/video-placeholder.png') 50%;
    background-size: cover;
    border-radius: 4px;
    display: block;
    width: 316px;
    height: 178px;   /* 对齐 B站 投稿卡封面 316×178（16:9） */
    overflow: hidden;
    position: relative;
}

.cover img {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
    image-rendering: crisp-edges;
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
    line-height: 20px;
    height: 38px;
    margin-top: 6px;
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    overflow: hidden;
    text-overflow: ellipsis;
    word-break: break-word;
    line-break: anywhere;
    font-size: 12px;
}

.small-item .meta {
    color: #999;
    white-space: nowrap;
    font-size: 0;
    margin-top: 5px;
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
    float: left;
    margin: 0 20px 28px 0;
}

.fav-covers {
    border: 1px solid #ccd0d7;
    border-radius: 4px;
    display: block;
    width: 152px;
    height: 152px;
    margin-bottom: 11px;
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
    image-rendering: crisp-edges;
}

.fav-count {
    position: absolute;
    top: 10px;
    right: 10px;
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
    float: right;
    line-height: 24px;
}

.fav-item .name {
    display: block;
    font-size: 18px;
    font-family: Microsoft Yahei UI Light, Microsoft Yahei Light;
    line-height: 24px;
    width: 7em;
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
    margin-left: 12px;   /* B站 两个 pill 间距 12 */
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
    padding-bottom: 17px;
}
.pinned-cover {
    display: block;   /* <a> 默认 inline，inline 元素 width/height 无效 */
    position: relative;
    flex: 0 0 31.87%;   /* B站 封面 = 内容区 × 31.87%（524/1644、403/1265 同值） */
    aspect-ratio: 524 / 295;   /* B站 524×295 / 403×223 同比例 */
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
    float: right;
    width: 300px;   /* B站 .aside 右栏 300（x=content 右缘+36 gap） */
}

.col-2 .section {
    background: #fff;
    border: 1px solid #eee;
    border-radius: 4px;
    padding: 15px 20px 18px;
    margin-bottom: 10px;
}

/* 模仿 B站 右栏占位卡（认证/创作中心/公告） */
.aside-card .auth-title {
    color: var(--brand_pink);
    font-size: 16px;
    font-weight: 700;
    line-height: 24px;
}
.aside-card .auth-title b {
    font-weight: 700;
}
.aside-card .auth-desc {
    color: #99a2aa;
    font-size: 13px;
    line-height: 20px;
    margin-top: 6px;
}
.creator-card .creator-title {
    color: var(--text1);
    font-size: 16px;
    line-height: 24px;
}
.creator-list {
    margin-top: 10px;
}
.creator-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 11px 0;
    color: var(--text1);
    font-size: 14px;
    cursor: pointer;
    border-bottom: 1px solid #f1f2f3;
    transition: color .2s ease;
}
.creator-item:last-child {
    border-bottom: none;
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
    min-height: 150px;   /* 模仿 B站 公告空态大卡（h232） */
}

.user-info .user-info-title {
    display: -ms-flexbox;
    display: flex;
    -ms-flex-pack: justify;
    justify-content: space-between;
    box-sizing: border-box;
    padding-bottom: 18px;
    border-bottom: 1px solid #e5e9ef;
    margin-bottom: 10px;
}

.info-title {
    line-height: 23px;
    font-size: 14px;
    color: #222;
    font-family: Microsoft YaHei;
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
}

.info-wrap {
    -ms-flex-negative: 0;
    flex-shrink: 0;
    width: 139px;
    margin: 10px 0;
    white-space: nowrap;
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

@media (min-width: 1420px) {
    /* .col-1 宽度已改为单栏 auto（对齐 B站 .content），不再固定 880px */

    .video-content .small-item:nth-child(4n+1), .love-content .small-item:nth-child(4n+1), .coin-content .small-item:nth-child(4n+1) {
        padding-left: 10px;
    }

    .video-content .small-item:nth-child(5n+1), .love-content .small-item:nth-child(5n+1), .coin-content .small-item:nth-child(5n+1) {
        padding-left: 0;
    }

    .video-content .small-item:nth-child(5n+5), .love-content .small-item:nth-child(5n+5), .coin-content .small-item:nth-child(5n+5) {
        padding-right: 0;
    }
}
</style>