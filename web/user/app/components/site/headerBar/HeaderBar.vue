<template>
    <div class="header-bar" :class="{ 'slide-down': isFixHeaderBar, 'light-background': lightBackground, 'home-navigation': activityEntry }">
        <!-- 左边 -->
        <div class="left-entry">
            <div
                class="entry-title"
                v-if="isFixHeaderBar"
                @mouseenter="isOpen = true"
                @mouseleave="isOpen = false"
                @click="this.$biliSiteNavigate('www', '/')"
            >
                <picture class="logo">
                    <img src="@/assets/site/img/logo-pink.png" alt="">
                </picture>
                <span>首页</span>
                <i class="iconfont icon-xiajiantou" :class="isOpen ? 'arrow-down' : ''"></i>
            </div>
            <div class="entry-title" v-else @click="this.$biliSiteNavigate('www', '/')">
                <i class="iconfont icon-dianshi"></i>
                <span>首页</span>
            </div>
            <a class="default-entry" :href="$biliSiteHref('www', '/anime/')" target="_blank" rel="noopener">
                <span>番剧</span>
            </a>
            <HeaderMenuLink v-if="!usesFullNavigation" kind="manga" label="漫画" :href="$biliSiteHref('manga', '/')" />
            <a class="default-entry" :href="$biliSiteHref('live', '/')" target="_blank" rel="noopener">
                <span>直播</span>
            </a>
            <HeaderMenuLink kind="game" label="游戏中心" :href="$biliSiteHref('game', '/platform')" />
            <a class="default-entry" :href="$biliSiteHref('show', '/platform/home.html')" target="_blank" rel="noopener">
                <span>会员购</span>
            </a>
            <HeaderMenuLink v-if="usesFullNavigation" kind="manga" label="漫画" :href="$biliSiteHref('manga', '/')" />
            <HeaderMenuLink v-if="usesFullNavigation" kind="match" label="赛事" :href="$biliSiteHref('www', '/match/home/')" />
            <HeaderMenuLink v-if="activityEntry" kind="activity" label="活动" :href="$biliSiteHref('www', '/blackboard/era/reward-activity-list-page.html#/list')" />
            <HeaderMenuLink v-if="!isFixHeaderBar || usesFullNavigation" kind="download" label="下载客户端" :href="$biliSiteHref('app', '/')" />
        </div>
        <!-- 中间 -->
        <div class="center-search-container" :style="isShowSearchInput ? '' : 'display: none;'">
            <div class="center-search__bar" :class="isSearchPopShow ? 'is-focus' : ''">
                <!-- 输入框 -->
                <div
                    id="nav-searchform"
                    :class="isSearchPopShow ? 'nav-searchform-active' : ''"
                    ref="searchForm"
                >
                    <div class="nav-search-content">
                        <el-input
                            class="nav-search-input"
                            :class="isSearchPopShow ? 'nav-search-input-active' : ''"
                            v-model="searchInput"
                            placeholder="请输入搜索内容"
                            @focus="searchPopShow()"
                            @keyup.enter="goSearch"
                            @input="handleInput"
                            @compositionstart="isComposite = true"
                            @compositionend="compositionend"
                        ></el-input>
                    </div>
                    <div
                        class="nav-search-clean"
                        :style="searchInput == '' ? 'display: none;' : ''"
                        @click.stop="searchInput = ''"
                    >
                        <!-- <i class="iconfont icon-close"></i> -->
                        <el-icon size="16"><CircleCloseFilled /></el-icon>
                    </div>
                    <div class="nav-search-btn" @click="goSearch">
                        <i class="iconfont icon-sousuo"></i>
                    </div>
                </div>
                <!-- 气泡框 -->
                <div class="search-panel" :style="isSearchPopShow ? '' : 'display: none;'" ref="searchPop">
                    <div class="history" v-if="searchInput == ''">
                        <div class="header">
                            <div class="title">搜索历史</div>
                            <div class="clear" @click.stop="removeAllHistories">清空</div>
                        </div>
                        <div class="histories-wrap" :style="isHistoryOpen ? 'max-height: 171px;' : 'max-height: 91px;'">
                            <div class="histories">
                                <div class="history-item" v-for="(item, index) in histories" :key="index">
                                    <div class="history-text" @click.stop="clickItemToSearch(item)">
                                        {{ item }}
                                    </div>
                                    <div class="close" @click.stop="removeHistory(index)">
                                        <i class="iconfont icon-close"></i>
                                    </div>
                                </div>
                            </div>
                        </div>
                        <div class="history-fold" v-if="isHistoryOpen" @click.stop="isHistoryOpen = false;">
                            <div class="fold-text">收起</div>
                            <i class="iconfont icon-xiajiantou" style="transform: rotate(180deg); /* 旋转 180 度 */"></i>
                        </div>
                        <div class="history-fold" v-else @click.stop="isHistoryOpen = true;">
                            <div class="fold-text">展开更多</div>
                            <i class="iconfont icon-xiajiantou"></i>
                        </div>
                    </div>
                    <div class="trending" v-if="searchInput == ''">
                        <div class="header">
                            <div class="title">mybili热搜</div>
                        </div>
                        <div class="trendings-double" v-if="screenWidth >= 1450">
                            <div class="trendings-col" style="max-width: calc(50% - 5px);">
                                <div
                                    class="trending-item"
                                    v-for="(item, index) in this.$store.state.trendings.filter((itm, idx) => idx % 2 === 0)"
                                    :key="index"
                                >
                                    <div class="trending-wrap"  @click.stop="clickItemToSearch(item.content)">
                                        <div class="trendings-rank" :class="index < 2 ? 'topThree' : ''">{{ index * 2 + 1 }}</div>
                                        <div class="trendings-text">{{ item.content }}</div>
                                        <img src="@/assets/site/img/icon_new.png" alt="" class="trending-mark" v-if="item.type === 1">
                                        <img src="@/assets/site/img/icon_hot.png" alt="" class="trending-mark" v-if="item.type === 2">
                                    </div>
                                </div>
                            </div>
                            <div class="trendings-col" style="max-width: calc(50% - 5px);">
                                <div
                                    class="trending-item"
                                    v-for="(item, index) in this.$store.state.trendings.filter((itm, idx) => idx % 2 !== 0)"
                                    :key="index"
                                >
                                    <div class="trending-wrap" @click.stop="clickItemToSearch(item.content)">
                                        <div class="trendings-rank" :class="index < 1 ? 'topThree' : ''">{{ index * 2 + 2 }}</div>
                                        <div class="trendings-text">{{ item.content }}</div>
                                        <img src="@/assets/site/img/icon_new.png" alt="" class="trending-mark" v-if="item.type === 1">
                                        <img src="@/assets/site/img/icon_hot.png" alt="" class="trending-mark" v-if="item.type === 2">
                                    </div>
                                </div>
                            </div>
                        </div>
                        <div class="trendings-double" v-else>
                            <div class="trendings-col" style="margin-right: unset;">
                                <div
                                    class="trending-item"
                                    v-for="(item, index) in this.$store.state.trendings"
                                    :key="index"
                                >
                                    <div class="trending-wrap" @click.stop="clickItemToSearch(item.content)">
                                        <div class="trendings-rank" :class="index < 3 ? 'topThree' : ''">{{ index + 1 }}</div>
                                        <div class="trendings-text">{{ item.content }}</div>
                                        <img src="@/assets/site/img/icon_new.png" alt="" class="trending-mark" v-if="item.type === 1">
                                        <img src="@/assets/site/img/icon_hot.png" alt="" class="trending-mark" v-if="item.type === 2">
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>
                    <div class="suggestions" v-if="searchInput != ''">
                        <div class="suggest-item"
                            v-for="(item, index) in matchingWord"
                            :key="index"
                            v-html="highlightKeyword(item)"
                            @click.stop="clickItemToSearch(item)"
                        ></div>
                    </div>
                </div>
            </div>
        </div>
        <!-- 右边 -->
        <div class="right-entry">
            <!-- 未登录状态 -->
            <div class="header-avatar-wrap" v-if="!this.$store.state.isLogin || !hasUserIdentity">
                <VPopover :gap="0" pop-style="padding-top: 19px;">
                    <template #reference><span class="avatar-login-trigger"><button class="default-login" @click="openLoginDialog()">登录</button></span></template>
                    <template #content><HeaderNavPanel kind="login" @login="openLoginDialog()" /></template>
                </VPopover>
            </div>
            <!-- 登录后显示头像 -->
            <div v-else class="header-avatar-wrap" @mouseenter="handleMouseEnter" @mouseleave="handleMouseLeave">
                <a :href="$biliSiteHref('space', `/${user.uid}`)" target="_blank" class="header-avatar-wrap--container mini-avatar--small">
                    <picture class="v-img">
                        <img :src="user.avatar_url" :alt="`${user.nickname}的头像`" />
                    </picture>
                </a>
                <div class="v-popover to-bottom">
                    <div class="avatar-panel-popover" :class="isPopoverShow ? 'popShow' : 'popHide'" :style="{ display: popoverDisplay }">
                        <a :href="$biliSiteHref('space', `/${user.uid}`)" target="_blank" class="nickname" :class="user.vip !== 0 ? 'vip-name' : ''">
                            <span>{{ user.nickname }}</span>
                        </a>
                        <div class="vip-level-tag">
                            <div class="vip-tag" v-if="user.vip !== 0">
                                {{ user.vip === 1 ? '月度' : user.vip === 2 ? '季度' : '年度' }}大会员
                            </div>
                            <VLevel class="level" :level="handleLevel(user.exp)" :size="12"></VLevel>
                            <div class="gender female" v-if="user.gender == 0"><el-icon size="12"><Female /></el-icon></div>
                            <div class="gender male" v-if="user.gender == 1"><el-icon size="12"><Male /></el-icon></div>
                        </div>
                        <div class="coins">
                            <span class="coins-text">硬币: </span>
                            <span class="coins-num">{{ user.coin }}</span>
                        </div>
                        <div class="counts">
                            <a :href="$biliSiteHref('space', `/${user.uid}/fans/follow`)" target="_blank" class="counts-item">
                                <div class="count-num">{{ handleNum(user.followsCount) }}</div>
                                <div class="count-text">关注</div>
                            </a>
                            <a :href="$biliSiteHref('space', `/${user.uid}/fans/fans`)" target="_blank" class="counts-item">
                                <div class="count-num">{{ handleNum(user.fansCount) }}</div>
                                <div class="count-text">粉丝</div>
                            </a>
                            <a :href="$biliSiteHref('space', `/${user.uid}/dynamic`)" target="_blank" class="counts-item">
                                <div class="count-num">{{ handleNum(user.dynamicCount) }}</div>
                                <div class="count-text">动态</div>
                            </a>
                        </div>
                <div class="single-item middle" @click="this.$biliSiteNavigate('account', '/account/home', '_blank')">
                            <div class="single-item-left">
                                <el-icon size="16"><User /></el-icon>
                                <span>个人中心</span>
                            </div>                            
                            <el-icon><ArrowRightBold /></el-icon>
                        </div>
                <div class="single-item middle" @click="this.$biliSiteNavigate('member', '/platform/upload-manager/manuscript', '_blank')">
                            <div class="single-item-left">
                                <el-icon size="16"><Document /></el-icon>
                                <span>投稿管理</span>
                            </div>                            
                            <el-icon><ArrowRightBold /></el-icon>
                        </div>
                        <div class="single-item middle" @click="noPage">
                            <div class="single-item-left">
                                <el-icon size="16"><Star /></el-icon>
                                <span>推荐服务</span>
                            </div>                            
                            <el-icon><ArrowRightBold /></el-icon>
                        </div>
                        <div class="placeholder"></div>
                        <div class="single-item logout" @click="logout">
                            <i class="iconfont icon-dengchu"></i>
                            <span>退出登录</span>
                        </div>
                    </div>
                </div>
            </div>
            <div class="vip-wrap">
                <VPopover :gap="0" pop-style="padding-top: 15px;">
                    <template #reference><a class="right-entry--outside" :href="$biliSiteHref('account', '/big')" target="_blank" rel="noopener"><HeaderEntryIcon name="vip" /><span>大会员</span></a></template>
                    <template #content><HeaderNavPanel kind="vip" /></template>
                </VPopover>
            </div>
            <div class="v-popover-wrap">
                <VPopover :gap="0" pop-style="padding-top: 15px;">
                    <template #reference>
                        <div class="red-num--dynamic" v-if="user.uid && msgUnread > 0">{{ msgUnread > 99 ? '99+' : msgUnread }}</div>
                <button type="button" class="right-entry--outside" @click="this.$store.state.isLogin ? this.$biliSiteNavigate('message', '/whisper', '_blank') : openLoginDialog();">
                            <HeaderEntryIcon name="message" />
                            <span>消息</span>
                        </button>
                    </template>
                    <template #content>
                        <div class="message-entry-popover" v-if="this.$store.state.isLogin">
                            <div class="message-inner-list">
                        <div class="message-inner-list__item" @click="this.$biliSiteNavigate('message', '/reply', '_blank')">
                                    回复我的
                                    <span class="notify-number" v-if="this.$store.state.msgUnread[0] > 0">
                                        {{ this.$store.state.msgUnread[0] <= 99 ? this.$store.state.msgUnread[0] : '99+' }}
                                    </span>
                                </div>
                        <div class="message-inner-list__item" @click="this.$biliSiteNavigate('message', '/at', '_blank')">
                                    @ 我的
                                    <span class="notify-number" v-if="this.$store.state.msgUnread[1] > 0">
                                        {{ this.$store.state.msgUnread[1] <= 99 ? this.$store.state.msgUnread[1] : '99+' }}
                                    </span>
                                </div>
                        <div class="message-inner-list__item" @click="this.$biliSiteNavigate('message', '/love', '_blank')">
                                    收到的赞
                                    <span class="notify-number" v-if="this.$store.state.msgUnread[2] > 0">
                                        {{ this.$store.state.msgUnread[2] <= 99 ? this.$store.state.msgUnread[2] : '99+' }}
                                    </span>
                                </div>
                        <div class="message-inner-list__item" @click="this.$biliSiteNavigate('message', '/system', '_blank')">
                                    系统消息
                                    <span class="notify-number" v-if="this.$store.state.msgUnread[3] > 0">
                                        {{ this.$store.state.msgUnread[3] <= 99 ? this.$store.state.msgUnread[3] : '99+' }}
                                    </span>
                                </div>
                        <div class="message-inner-list__item" @click="this.$biliSiteNavigate('message', '/whisper', '_blank')">
                                    我的消息
                                    <span class="notify-number" v-if="this.$store.state.msgUnread[4] > 0">
                                        {{ this.$store.state.msgUnread[4] <= 99 ? this.$store.state.msgUnread[4] : '99+' }}
                                    </span>
                                </div>
                            </div>
                        </div>
                        <div class="not-login" v-else>
                            <p class="not-login-tips">登录即可查看消息记录</p>
                            <div class="not-login-btn" @click="openLoginDialog();">
                                立即登录
                            </div>
                        </div>
                    </template>
                </VPopover>
            </div>
            <div class="v-popover-wrap">
                <VPopover :gap="0" pop-style="padding-top: 15px;">
                    <template #reference>
                        <button type="button" class="right-entry--outside" @click="this.$store.state.isLogin ? openNewPage('/dynamic') : openLoginDialog();">
                            <HeaderEntryIcon name="dynamic" />
                            <span>动态</span>
                        </button>
                    </template>
                    <template #content>
                        <DynamicDropdown v-if="this.$store.state.isLogin" />
                        <div class="not-login" v-else>
                            <p class="not-login-tips">登录即可查看关注动态</p>
                            <div class="not-login-btn" @click="openLoginDialog();">
                                立即登录
                            </div>
                        </div>
                    </template>
                </VPopover>
            </div>
            <div class="v-popover-wrap">
                <VPopover :gap="0" :align="this.$store.state.isLogin ? 'end' : 'center'" pop-style="padding-top: 15px;">
                    <template #reference>
                        <button type="button" class="right-entry--outside" @click="this.$store.state.isLogin ? openFavorites() : openLoginDialog();">
                            <HeaderEntryIcon name="favorite" />
                            <span>收藏</span>
                        </button>
                    </template>
                    <template #content>
                        <FavoriteDropdown v-if="this.$store.state.isLogin" />
                        <div class="not-login" v-else>
                            <p class="not-login-tips">登录即可查看我的收藏</p>
                            <div class="not-login-btn" @click="openLoginDialog();">
                                立即登录
                            </div>
                        </div>
                    </template>
                </VPopover>
            </div>
            <div class="v-popover-wrap">
                <VPopover :gap="0" :align="this.$store.state.isLogin ? 'end' : 'center'" pop-style="padding-top: 15px;">
                    <template #reference>
                        <button type="button" class="right-entry--outside" @click="this.$store.state.isLogin ? openNewPage('/account/history') : openLoginDialog();">
                            <HeaderEntryIcon name="history" />
                            <span>历史</span>
                        </button>
                    </template>
                    <template #content>
                        <HistoryDropdown v-if="this.$store.state.isLogin" />
                        <div class="not-login" v-else>
                            <p class="not-login-tips">登录即可查看历史记录</p>
                            <div class="not-login-btn" @click="openLoginDialog();">
                                立即登录
                            </div>
                        </div>
                    </template>
                </VPopover>
            </div>
            <div 
                class="right-entry-item"
            @click="this.$store.state.isLogin ? this.$biliSiteNavigate('member', '/platform/home', '_blank') : openLoginDialog();"
            >
                <div class="right-entry--outside">
                    <HeaderEntryIcon name="creator" />
                    <span>创作中心</span>
                </div>
            </div>
            <VPopover class="right-entry-item right-entry-item--upload" align="end" :gap="0" pop-style="padding-top: 19px;">
                <template #reference><button class="upload-buttom" @click="this.$store.state.isLogin ? this.$biliSiteNavigate('member', '/platform/upload/video/frame', '_blank') : openLoginDialog()"><i class="iconfont icon-shangchuan" aria-hidden="true"></i><span>投稿</span></button></template>
                <template #content><HeaderNavPanel kind="upload" :logged-in="this.$store.state.isLogin" @login="openLoginDialog()" /></template>
            </VPopover>
        </div>
    </div>

    <el-dialog
        v-model="dialogVisible"
        :close-on-click-modal="false"
        destroy-on-close
        align-center
        width="820px"
        class="login-dialog--header"
    >
        <button class="dialog-close-btn" @click="dialogVisible = false">
            <el-icon><Close /></el-icon>
        </button>
        <div class="dialog-content-wrapper">
            <LoginRegister @loginSuccess="dialogVisible = false;"></LoginRegister>
        </div>
    </el-dialog>
</template>

<script lang="ts">
import { hasAuthSession } from "@/utils/auth.ts"
    let inTimer;  // 节流计时器
    let outTimer;
    import VPopover from '../popover/VPopover.vue';
    import HeaderMenuLink from './HeaderMenuLink.vue';
    import HeaderEntryIcon from './HeaderEntryIcon.vue';
    import HeaderNavPanel from './HeaderNavPanel.vue';
    import VLevel from '@/components/site/UserCard/VLevel.vue';
    import LoginRegister from '../loginRegister/LoginRegister.vue';
    import DynamicDropdown from '../dropdowns/DynamicDropdown.vue';
    import FavoriteDropdown from '../dropdowns/FavoriteDropdown.vue';
    import HistoryDropdown from '../dropdowns/HistoryDropdown.vue';
    import { ElMessage } from 'element-plus';
    import { handleNum, handleLevel, highlightKeyword } from '@/shared/utils/utils';
    import searchApi from '@/api/search';

    export default {
        name: "HeaderBarIndex",
        components: {
            VPopover,
            HeaderMenuLink, HeaderEntryIcon,
            HeaderNavPanel,
            VLevel,
            LoginRegister,
            DynamicDropdown,
            FavoriteDropdown,
            HistoryDropdown,
        },
        data() {
            return {
                // 首页是否展开频道
                isOpen: false,
                // 需要搜索的内容
                searchInput: "",
                // 是否正在输入中文
                isComposite: false,
                // 搜索推荐词
                matchingWord: [],
                // 是否显示搜索气泡框
                isSearchPopShow: false,
                // 搜索历史
                histories: [],
                // 是否展开搜索历史
                isHistoryOpen: false,
                // 头像气泡框的显隐
                popoverDisplay: "none",
                isPopoverShow: false,
                // 屏幕宽度
                screenWidth: window.innerWidth,
                // 登录弹窗
                dialogVisible: false,
            }
        },
        props: {
            activityEntry: { type: Boolean, default: false },
            lightBackground: {
                type: Boolean,
                default: false,
            },
            fullNavigation: {
                type: Boolean,
                default: false,
            },
            isSpaceHeader: {
                type: Boolean,
                default: false,
            },
            // 是否是固钉导航栏
            isFixHeaderBar: {
                type: Boolean,
                default() {
                    return false;
                }
            },
            // 是否显示搜索输入框
            isShowSearchInput: {
                type: Boolean,
                default() {
                    return true;
                }
            }
        },
        inject: {
        },
        computed: {
            usesFullNavigation() {
                return this.isSpaceHeader || this.fullNavigation;
            },
            hasUserIdentity() {
                const uid = String(this.user?.uid ?? '');
                return /^[1-9]\d*$/.test(uid);
            },
            user() {
                return this.$store.state.user;
            },
            // 计算消息未读数
            msgUnread() {
                let count = 0;
                for (var i = 0; i < 5; i++) {
                    count += this.$store.state.msgUnread[i];
                }
                return count;
            }
        },
        methods: {
            //////// 请求 ////////

            // 打开登录弹窗
            openLoginDialog() {
                this.dialogVisible = true;
            },

            // 获取搜索推荐
            async getMatchingWord() {
                if (this.searchInput.trim() === "") return;
                const keyword = encodeURIComponent(this.searchInput); // 对特殊字符进行编译
                const res = await this.$get("/search/word/get", {params: {keyword: keyword}});
                this.matchingWord = res.data.data;
                // console.log("推荐搜索词:", this.matchingWord);
            },



            //////// 事件 ////////

            // 边输入边查询相关搜索词条
            handleInput() {
                if (this.isComposite) return;   // 如果正在输入拼音 就终止触发函数
                this.getMatchingWord();
            },

            // 完成中文输入
            compositionend() {
                this.isComposite = false;
                this.handleInput();
            },

            // 前往搜索的回调
            goSearch() {
                this.searchPopHide();
                let input = this.searchInput.trim();
                const index = this.histories.indexOf(input);
                if (index != -1) {
                    // 值已存在，移除该值
                    this.histories.splice(index, 1);
                }
                this.histories.unshift(input);  // 在列表开头插入新记录
                this.saveToLocalStorage();
                if (input === "") {
                    // 输入空白符跳转搜索首页
                    this.openNewPage("/search");
                } else {
                    // 否则就跳搜索详情页
                    this.openNewPage(`/search/video?keyword=${input}`);
                }
            },

            // 显示搜索气泡框
            searchPopShow() {
                this.isSearchPopShow = true;
                this.getMatchingWord();
                // console.log("显示热搜框: ", this.isSearchPopShow);
            },

            // 隐藏搜索气泡框
            searchPopHide() {
                this.isSearchPopShow = false;
                // console.log("显示热搜框: ", this.isSearchPopShow);
            },

            // 点击搜索框和气泡框外的空白处关闭气泡
            handleOutsideClick(event) {
                const formElement = this.$refs.searchForm; // 输入框元素
                const popoverElement = this.$refs.searchPop; // 气泡框元素
                if (
                    !formElement.contains(event.target)
                    &&! popoverElement.contains(event.target)
                ) {
                    this.searchPopHide();
                }
            },

            // 将搜索历史提交到后端（未登录时写本地）
            saveToLocalStorage() {
                if (this.histories.length > 0) {
                    if (hasAuthSession()) {
                        searchApi.addSearchHistory(this.histories[0]);
                    } else {
                        localStorage.setItem("historiesSearch", JSON.stringify(this.histories));
                    }
                }
            },

            // 加载搜索历史（登录走后端，未登录读本地）
            async loadFromLocalStorage() {
                if (hasAuthSession()) {
                    const res = await searchApi.getSearchHistory();
                    if (res && res.data) {
                        this.histories = res.data;
                    }
                } else {
                    try {
                        this.histories = JSON.parse(localStorage.getItem("historiesSearch") || "[]");
                    } catch (e) {
                        this.histories = [];
                    }
                }
            },

            // 在输入框按下回车的回调
            onSubmit(e) {
                // console.log(e);
                if (e.key === 'Enter') {
                    this.goSearch();
                }
            },

            // 删除单个搜索历史
            async removeHistory(index) {
                this.histories.splice(index, 1);
                if (hasAuthSession()) {
                    await searchApi.clearSearchHistory();
                    for (const kw of [...this.histories].reverse()) {
                        await searchApi.addSearchHistory(kw);
                    }
                } else {
                    localStorage.setItem("historiesSearch", JSON.stringify(this.histories));
                }
            },

            // 清空全部搜索历史
            async removeAllHistories() {
                this.histories = [];
                if (hasAuthSession()) {
                    await searchApi.clearSearchHistory();
                } else {
                    localStorage.removeItem("historiesSearch");
                }
            },

            // 点击条目搜索
            clickItemToSearch(value) {
                this.searchInput = value;
                this.goSearch();
            },

            // 悬浮头像时，气泡的显隐
            handleMouseEnter() {
                clearTimeout(outTimer);     // 这里要清除隐藏的计时器，否则在0.2秒内出入头像，会导致头像变大但气泡突然消失
                inTimer = setTimeout(() => {
                    this.popoverDisplay = "";
                    this.isPopoverShow = true;
                }, 100);
            },
            handleMouseLeave() {
                clearTimeout(inTimer);    // 清除显示计时器防止快速经过头像时的气泡闪烁
                this.isPopoverShow = false;
                outTimer = setTimeout(() => {
                    this.popoverDisplay = "none";
                }, 200);
            },

            updateScreenWidth() {
                this.screenWidth = window.innerWidth;
            },

            // 退出登录
            logout() {
                this.$store.dispatch("logout");
            },

            // 打开新标签页
            openNewPage(route) {
                window.open(this.$biliSiteHref('www', route), '_blank', 'noopener,noreferrer');
            },

            openFavorites() {
                const uid = this.$store?.state?.user?.uid;
                if (uid) this.$biliSiteNavigate('space', `/${uid}/favlist`, '_blank');
                else this.openLoginDialog();
            },

            // 处理大于一万的数字
            handleNum(number) {
                return handleNum(number);
            },

            // 计算用户等级
            handleLevel(exp) {
                return handleLevel(exp);
            },

            // 高亮关键词
            highlightKeyword(text) {
                return highlightKeyword(this.searchInput, text);
            },

            noPage() {
                ElMessage.warning("该功能暂未开放");
            }
        },
        mounted() {
            // 页面渲染后创建点击事件的监听器
            window.addEventListener("click", this.handleOutsideClick);
            // 在页面加载时从本地存储中加载搜索历史
            this.loadFromLocalStorage();
            // 监听窗口大小变化，更新屏幕宽度
            window.addEventListener('resize', this.updateScreenWidth);
        },
        beforeUnmount() {
            // 页面结束渲染前销毁事件的监听器
            window.removeEventListener("click", this.handleOutsideClick);
            window.removeEventListener('resize', this.updateScreenWidth);
        },
        watch: {
            "$store.state.openLogin"(curr) {
                if (curr) {
                    this.openLoginDialog();
                }
            }
        }
    }
</script>

<style scoped>
.header-bar {
    box-sizing: border-box; /* 让内边距不增加宽度 */
    position: absolute;   /* 首页顶部导航覆盖头图，保持透明，不占用头图的文档流高度 */
    left: 50%;   /* 在 max-width 2560 的头部容器内居中 */
    transform: translateX(-50%);
    top: 0;
    z-index: 1002;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 24px;
    max-width: 2560px;
    width: 100%;
    height: 64px;
}

.left-entry {
    color: #fff;
    display: flex;
    align-items: center;
    flex-shrink: 0;     /*容器空间不足时不缩小，即固定大小*/
    margin-right: 0;    /* 对齐 B 站 getComputedStyle：left-entry margin-right 为 0 */
    border: 0;
    font-family: inherit;
    font-size: 100%;
    font-weight: 400;
    font-style: normal;
    line-height: 1.25;
}

.slide-down {
    position: fixed;
    top: 0;
    left: 50%;   /* 吸顶也保持居中（.header-bar translateX(-50%) 同源） */
    animation: headerSlideDown .3s linear forwards;
    background: var(--bg1);
    box-shadow: 0 2px 4px rgba(0,0,0,.08);
    background: var(--bg1_float);
}

.logo {
    height: 40%;
    display: flex;
    align-items: center;
    margin-right: 10px;
}

.logo img {
    height: 100%;
}

.icon-xiajiantou {
    margin-left: 5px;
}

.entry-title {
    display: flex;
    align-items: center;
}

.entry-title .icon-xiajiantou {
    transition: transform .3s;
    transform: rotate(0);
    font-weight: 600;
}

.arrow-down {
    transform: rotate(180deg) !important;
}

.default-entry span {
    display: inline-block;
    position: relative;
}

.download-entry {
    margin-left: 10px;
}

.slide-down .entry-title,
.slide-down .default-entry,
.slide-down .download-entry {
    color: var(--text1);
}

.entry-title,
.default-entry,
.download-entry {
    height: 64px;
    line-height: 64px;
    color: #fff;
    font-size: 14px;
    cursor: pointer;
    margin-right: 20px;   /* 对齐 B 站 getComputedStyle：导航项右间距 20px */
}

.header-bar.light-background:not(.slide-down) .entry-title,
.header-bar.light-background:not(.slide-down) .default-entry,
.header-bar.light-background:not(.slide-down) .download-entry {
    color: var(--text1);
}

/* 顶部导航字号阶梯（对齐 B 站 .trigger-text：≥2200px 放大到 16px） */
@media (min-width: 2200px) {
    .entry-title,
    .default-entry,
    .download-entry {
        font-size: 16px;
    }
}

.icon-dianshi, .icon-xiazai {
    margin-right: 5px;
}

.center-search-container {
    flex: 1 auto; /* 宽度占80% 居中*/
    height: 40px;
}

.center-search-container .is-focus {
    box-shadow: 0 0 30px rgba(0,0,0,.1);
    border-radius: 8px;
}

.header-bar .center-search-container .center-search__bar {
    position: relative;
    margin: 0 auto;
    min-width: 181px;
    max-width: 500px;
}

.is-focus #nav-searchform {
    background-color: #fff;
    border-bottom: none;
}

#nav-searchform {
    display: flex;
    align-items: center;
    padding: 0 48px 0 4px;
    position: relative;
    z-index: 1;
    overflow: hidden;
    border: 1px solid var(--line_regular);
    height: 40px;
    border-radius: 8px;
    background-color: var(--graph_bg_regular);
    opacity: .9;
    transition: background-color .3s;
}

.nav-searchform-active {
    transition: background-color 0s !important;
    border-radius: 8px 8px 0 0 !important;
}

#nav-searchform:hover {
    background-color: #fff;
    opacity: 1;
}

.nav-search-content {
    flex: 1;
}

.nav-search-input /deep/ .el-input__wrapper {
    background-color: #FFFFFF00;
    border-radius: 6px;
    box-shadow: none;
    padding: 1px 30px 1px 11px;
}

.nav-search-input-active /deep/ .el-input__wrapper {
    background-color: #0000001A;
}

.nav-search-input /deep/ .el-input__inner {
    color: var(--text2);
}

.nav-search-input /deep/ .el-input__inner:focus {
    color: var(--text1);
}

.nav-search-clean {
    position: absolute;
    width: 16px;
    height: 16px;
    right: 55px;
    cursor: pointer;
    color: var(--graph_weak);
}

.nav-search-clean:hover {
    color: var(--graph_icon);
}

.nav-search-btn {
    position: absolute;
    right: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    border-radius: 6px;
    color: var(--text1);
    line-height: 32px;
    cursor: pointer;
    transition: background-color .3s;
}

.nav-search-btn:hover {
    background-color: var(--graph_bg_thick);
}

.icon-sousuo {
    font-size: 18px;
}

.header-bar .search-panel {
    width: 100%;
    max-height: 612px;
    overflow-y: auto;
    background: var(--bg1);
    border: 1px solid var(--line_regular);
    border-top: none;
    border-radius: 0 0 8px 8px;
    padding: 13px 0 16px;
    -webkit-font-smoothing: antialiased;
}

.header-bar .header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 16px;
}

.header-bar .header .title {
    height: 24px;
    font-size: 16px;
    line-height: 24px;
}

.header-bar .header .clear {
    font-size: 12px;
    line-height: 15px;
    height: 15px;
    color: var(--text3);
    cursor: pointer;
}

.header-bar .header .clear:hover {
    color: var(--text2);
}

.header-bar .histories-wrap {
    padding: 0 16px;
    overflow: hidden;
}

.header-bar .histories {
    display: flex;
    flex-wrap: wrap;
    margin-top: 12px;
    margin-right: -10px;
    margin-bottom: 4px;
}

.header-bar .histories .history-item {
    position: relative;
    box-sizing: border-box;
    height: 30px;
    padding: 7px 10px 8px;
    font-size: 12px;
    line-height: 15px;
    background: var(--graph_bg_thin);
    border-radius: 4px;
    margin-right: 10px;
    margin-bottom: 10px;
    cursor: pointer;
}

.header-bar .histories .history-item .history-text {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 96px;
    color: var(--text2);
}

.header-bar .histories .history-item .history-text:hover {
    color: var(--brand_pink);
}

.header-bar .histories .history-item .close {
    display: none;
    box-sizing: border-box;
    position: absolute;
    width: 13px;
    height: 13px;
    top: -6px;
    right: -3px;
    padding: 2px;
}

.header-bar .histories .history-item:hover .close {
    display: block;
}

.header-bar .histories .history-item .close i {
    font-size: 10px;
    color: #fff;
    background-color: #ccc;
    border-radius: 50%;
}

.header-bar .history-fold {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 70px;
    margin: 0 auto 14px;
    color: var(--text3);
    cursor: pointer;
}

.header-bar .history-fold:hover {
    color: var(--brand_pink);
}

.header-bar .fold-text {
    font-size: 12px;
    line-height: 15px;
    height: 15px;
}

.header-bar .trendings-double {
    display: flex;
    
}

.header-bar .trendings-double .trendings-col {
    flex: 1;
}

.header-bar .trendings-double .trendings-col:first-child {
    margin-right: 10px;
}

.header-bar .trending-wrap {
    box-sizing: border-box;
    height: 38px;
    display: flex;
    align-items: center;
    cursor: pointer;
    padding-left: 16px;
}

.header-bar .trending-item:hover {
    background-color: var(--graph_bg_thick);
}

.header-bar .trending-item .trendings-rank {
    margin-right: 10px;
    color: var(--text3);
}

.header-bar .trending-item .topThree {
    color: var(--text2) !important;
}

.header-bar .trending-item .trendings-text {
    font-size: 14px;
    line-height: 17px;
    height: 17px;
    margin-right: 6px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    letter-spacing: 0;
    color: var(--text2);
}

.header-bar .trending-item .trending-mark {
    height: 14px;
    margin-right: 16px;
}

.header-bar .suggestions {
    margin-top: -6px;
    margin-bottom: -6px;
}

.header-bar .suggest-item {
    height: 32px;
    display: block;
    line-height: 32px;
    font-size: 14px;
    position: relative;
    text-align: left;
    white-space: nowrap;
    text-overflow: ellipsis;
    overflow: hidden;
    cursor: pointer;
    padding: 0 16px;
    margin-bottom: 4px;
}

.header-bar .suggest-item:hover, .header-bar .suggest-item:focus {
    outline: none;
    background: var(--graph_bg_thick);
}

.right-entry {
    display: flex;
    align-items: center;
    margin-left: 20px;
    flex-shrink: 0;     /*容器空间不足时不缩小，即固定大小*/
}

.default-login {
    border: 0; padding: 0; font: inherit; cursor: pointer;
    position: absolute;
    top: 5px;
    left: 10px;
    z-index: 2;
    display: block;
    width: 36px;   /* 对齐 B站 .header-avatar-unlogin-entry 36×36（原 38） */
    height: 36px;
    border-radius: 50%;
    background-color: #00aeec;
    text-align: center;
    line-height: 36px;
    color: rgba(255, 255, 255, 0.9);
}

.header-avatar-wrap {
    position: relative;
    box-sizing: content-box;
    padding-right: 10px;
    width: 50px;
    height: 50px;
    cursor: pointer;
}

.header-avatar-wrap--container {
    position: relative;
    z-index: 2;
}

.mini-avatar--small {
    position: absolute;
    top: 5px;
    left: 10px;
    z-index: 2;
    display: block;
    width: 38px;
    height: 38px;
    border-radius: 50%;
    box-sizing: border-box;  /* 让内边距不增加宽度 */
    border: 2px solid #fff;
    transition: width 0.3s ease, height 0.3s ease, top 0.3s ease, left 0.3s ease; /* 添加平滑过渡效果 */
}

.v-img {
    position: relative;
    display: inline-block;
    line-height: 1;
    width: 100%;
    height: 100%;
    vertical-align: middle;
    border-radius: 50%;
    background-color: transparent;
}

/* 放大头像 */
.header-avatar-wrap:hover .mini-avatar--small {
    top: 15px;
    left: -35px;
    width: 90px;
    height: 90px;
}

.header-avatar-wrap:hover .mini-avatar--small.shrink {
    animation: shrink 0.3s both; /* 初始状态为缩小 */
}

@keyframes shrink {
  to {
    transform: scale(1); /* 缩小到原始大小 */
  }
}

.v-img img {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: inherit;
    border-radius: 50%;
    image-rendering: -webkit-optimize-contrast;
}

.v-popover {
    position: absolute;
    z-index: 1;
    padding-top: 20px;
    margin-left: -20px;
    cursor: default;
}

.to-bottom {
    top: 100%;
    left: 50%;
    transform: translate3d(-50%,0,0);   /* 水平左移半个元素身位，使其水平与父元素居中 */
}

.avatar-panel-popover {
    width: 300px;
    background-color: #fff;
    border-radius: 8px;
    padding: 0 24px 18px;
    box-shadow: 0 0 30px rgba(0,0,0,.1);
    border: 1px solid var(--line_regular);
}

.popHide {
    animation: fade-out 0.2s ease-out forwards;
    transform-origin: top; /* 设置动画的旋转点为顶部 */
}

.popShow {
    animation: fade-in 0.2s ease-out forwards;
    transform-origin: top; /* 设置动画的旋转点为顶部 */
}

/* 淡入动画 */
@keyframes fade-in {
    0% {
        opacity: 0; /* 初始状态透明 */
        transform: translateY(-10px); /* 向上平移 10px，将元素隐藏在顶部 */
    }
    100% {
        opacity: 1; /* 最终状态不透明 */
        transform: translateY(0); /* 平移恢复到原始位置 */
    }
}

/* 淡出动画 */
@keyframes fade-out {
    0% {
        opacity: 1; /* 初始状态不透明 */
        transform: translateY(0);   /* 原始位置 */
    }
    100% {
        opacity: 0; /* 最终状态透明 */
        transform: translateY(-10px); /* 向上平移 10px，将元素隐藏在顶部 */
    }
}

.nickname {
    display: flex;
    justify-content: center;
    margin-top: 50px;
    margin-bottom: 6px;
    font-size: 18px;
    color: var(--text1);
}

.vip-level-tag {
    display: flex;
    align-items: center;
    justify-content: center;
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
    margin-right: 10px;
    overflow: hidden;
    white-space: nowrap;
    font-weight: 400;
    cursor: pointer;
}

.gender {
    height: 14px;
    width: 14px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
}

.female {
    background-color: var(--Pi2);
    color: var(--Pi5);
}

.male {
    background-color: var(--Lb2);
    color: var(--Lb5_u);
}

.vip-level-tag .iconfont {
    font-size: 12px;
    margin-right: 10px;
    line-height: 14px;
}

.level {
    margin-right: 10px;
}

.coins {
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 12px;
    margin: 6px 0;
}

.coins-text {
    margin-right: 5px;
    color: var(--text3);
}

.coins-num {
    color: var(--text1);
}

.counts {
    display: flex;
    justify-content: space-between;
    padding: 0 20px;
    margin: 6px 0 12px 0;
}

.counts-item {
    display: flex;
    justify-content: center;
    align-items: center;
    flex-direction: column;
    width: fit-content;
}

.count-num {
    font-size: 18px;
    color: #222222;
    transition: 0.3s;
}

.count-text {
    font-size: 12px;
    color: var(--text3);
    margin-top: 2px;
    transition: 0.3s;
}

.counts-item:hover .count-num, .counts-item:hover .count-text {
    color: var(--brand_pink);
}

.single-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 14px;
    height: 38px;
    border-radius: 8px;
    color: var(--text2);
    font-size: 14px;
    cursor: pointer;
    transition: background-color .3s;
    margin-bottom: 2px;
}

.single-item:hover {
    background-color: var(--graph_bg_regular);
}

.single-item-left {
    display: flex;
    align-items: center;
}

.single-item span {
    line-height: 14px;
    margin-left: 10px;
}

.placeholder {
    margin: 6px 0 12px 0;
    border-bottom: 1px solid #ddd;
}

.logout {
    display: flex;
    justify-content: initial !important; 
}

.red-num--dynamic {
    cursor: auto;
    user-select: none;
    -webkit-user-select: none;
    -moz-user-select: none;
    -ms-user-select: none;
    z-index: 1;
    position: absolute;
    top: -5px;
    left: 25px;
    padding: 0 4px;
    min-width: 15px;
    border-radius: 10px;
    background-color: var(--stress_red);
    color: #fff;
    font-size: 12px;
    line-height: 15px;
}

.slide-down .right-entry--outside .iconfont,
.header-bar.light-background:not(.slide-down) .right-entry--outside .iconfont {
    color: var(--text1);
}

.slide-down .right-entry--outside,
.header-bar.light-background:not(.slide-down) .right-entry--outside {
    border: 0; padding: 0; background: transparent; font-family: inherit; text-decoration: none;
    color: var(--text2);
}

.right-entry--outside {
    border: 0; padding: 0; background: transparent; font-family: inherit; text-decoration: none;
    display: flex;
    align-items: center;
    flex-direction: column;
    flex-shrink: 0;
    margin-right: 0;
    min-width: 50px;
    text-align: center;
    font-size: 13px;
    color: #fff;
    cursor: pointer;
}

.right-entry--outside .header-entry-icon { flex-shrink: 0; }
.right-entry--outside .iconfont {
    font-size: 20px;
    display: inline-block;
    position: relative;
}

.message-entry-popover {
    overflow: hidden;
    width: 142px;
}

.message-entry-popover .message-inner-list {
    display: flex;
    flex-direction: column;
    padding: 12px 0;
}

.message-entry-popover .message-inner-list__item {
    position: relative;
    display: flex;
    align-items: center;
    padding: 10px 0 10px 27px;
    color: var(--text2);
    text-align: left;
    font-size: 14px;
    transition: background-color .3s;
    cursor: pointer;
}

.message-entry-popover .message-inner-list__item:hover {
    background-color: var(--graph_bg_thick);
}

.notify-number {
    position: absolute;
    right: 17px;
    padding: 0 5px;
    border-radius: 8px;
    background: var(--stress_red);
    color: #fff;
    font-size: 12px;
    line-height: 16px;
}

.right-entry-item--upload {
    margin-left: 15px;
}

.not-login {
    min-height: 128px;
    user-select: none;
    -webkit-user-select: none;
    -moz-user-select: none;
    -ms-user-select: none;
    box-sizing: border-box;
    padding: 20px;
    width: 359px;
}

.not-login-tips {
    margin-bottom: 24px;
    font-size: 14px;
    line-height: 20px;
    text-align: center;
    color: var(--text3);
}

.not-login-btn {
    border-radius: 8px;
    color: #fff;
    background-color: #00aeec;
    height: 40px;
    width: 100%;
    text-align: center;
    line-height: 40px;
    cursor: pointer;
    transition: 0.3s;
}

.not-login-btn:hover {
    background-color: var(--Pi4);
}

.upload-buttom {
    border: 0; padding: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    margin-left: 16px;
    width: 90px;
    height: 34px;
    border-radius: 8px;
    background: #fb7299;
    color: #fff;
    text-align: center;
    font-size: 14px;
    line-height: 34px;
    cursor: pointer;
    transition: background-color .3s;
}

.upload-buttom:hover {
    background-color: #fc8bab;
}

.icon-shangchuan {
    margin-right: 5px;
    line-height: 34px;
    margin-top: -2px;
}

@media (max-width: 1279.9px) {
    .right-entry--outside {
        margin: 0 5px;
        min-width: 25px;
    }

    .upload-buttom {
        width: 34px;
        height: 34px;
        margin-left: 0;
    }

    .icon-shangchuan {
        margin-right: 0;
    } 

    .right-entry--outside span, .upload-buttom span {
        display: none;
    }

    .red-num--dynamic {
        left: 17px;
    }
}


.header-bar.slide-down .left-entry,
.header-bar.light-background .left-entry { color: var(--text1); }
.avatar-login-trigger { position: relative; display: block; width: 50px; height: 50px; }
.home-navigation { --header-link-gap: 20px; min-width: 1100px; left: max(50%, 550px); }
.home-navigation .left-entry { font-size: 14px; }
.home-navigation .entry-title, .home-navigation .default-entry { margin-right: var(--header-link-gap); }
.home-navigation .entry-title .icon-dianshi { font-size: 18px; margin-right: 6px; }
.home-navigation .center-search-container { min-width: 181px; margin-inline: 30px; }
.home-navigation .right-entry { margin-left: 0; }
.home-navigation .header-avatar-wrap { padding-right: 0; width: 50px; height: 50px; }
.home-navigation .default-login { left: 7px; top: 7px; }
.home-navigation .mini-avatar--small { left: 7px; top: 7px; width: 36px; height: 36px; }
.home-navigation .right-entry--outside { font-size: 13px; line-height: 1.6; text-decoration: none; }
.home-navigation .right-entry--outside .iconfont { font-size: 22px; line-height: 22px; }
.home-navigation .right-entry-item--upload { margin-left: 16px; }
.home-navigation .upload-buttom { margin-left: 0; }
@media (min-width: 2200px) {
    .home-navigation .left-entry { font-size: 16px; }
    .home-navigation .center-search-container { margin-inline: 50px; }
}
@media (min-width: 1367px) and (max-width: 1700.9px) {
    .home-navigation { --header-link-gap: 15px; }
    .home-navigation .center-search-container { margin-inline: 20px; }
    .home-navigation .right-entry-item--upload { margin-left: 10px; }
}
@media (max-width: 1366.9px) {
    .home-navigation { --header-link-gap: 10px; }
    .home-navigation .center-search-container { margin-inline: 10px; }
    .home-navigation .right-entry > :not(:last-child) { margin-right: 8px; }
    .home-navigation .right-entry--outside { min-width: 25px; margin: 0; }
    .home-navigation .right-entry-item--upload { margin-left: 8px; }
}

@media (max-width: 1099.9px) { .home-navigation .right-entry-item--upload { margin-left: 0; } }

/* 跳动效果 */
@keyframes jump {
  0%, 100% {
    transform: translateY(0); /* 起始和结束状态，图标回到原位 */
  }
  50% {
    transform: translateY(-5px); /* 中间状态，图标向上跳动 20px */
  }
}

.default-entry:hover span, .right-entry--outside:hover .iconfont, .right-entry--outside:hover .header-entry-icon {
    animation: jump 0.3s; /* 应用跳动动画效果 */
}
</style>

<!-- 登录弹窗外壳样式：el-dialog teleport 到 body，scoped 不生效，需全局块。
     类名 login-dialog--header 避开 app.vue 全局 .login-dialog 污染。 -->
<style>
/* 透明外壳，去掉默认 padding/圆角，宽度与登录面板保持820px。 */
.login-dialog--header.el-dialog,
.login-dialog--header .el-dialog {
    background: transparent; box-shadow: none; border-radius: 8px; overflow: visible;
    padding: 0 !important;
    --el-dialog-padding-primary: 0px;
}
.login-dialog--header .el-dialog__header { display: none; }
.login-dialog--header .el-dialog__title { display: none; }
.login-dialog--header .el-dialog__body { padding: 0; background: transparent; }
/* 去掉 el-dialog 内层 body wrapper 的默认 padding，保证内部面板满宽。 */
.login-dialog--header .el-dialog__body .el-dialog__body,
.login-dialog--header .el-overlay-dialog .el-dialog { padding: 0; }
.login-dialog--header .el-dialog__footer { display: none; }
.login-dialog--header .dialog-content-wrapper {
    position: relative;
    background: #fff;
    border-radius: 8px;
    overflow: visible;
    padding: 0;
    box-shadow: 0 1px 5px rgba(0, 0, 0, 0.12);
}
/* 关闭按钮（对齐 B站 面板右上角） */
.login-dialog--header .dialog-close-btn {
    position: absolute; top: 20px; right: 20px; width: 32px; height: 32px;
    border-radius: 50%; background: transparent; border: none;
    display: flex; align-items: center; justify-content: center;
    cursor: pointer; z-index: 10; box-shadow: none; transition: background 0.2s;
}
.login-dialog--header .dialog-close-btn:hover { background: #f1f2f3; transform: none; }
.login-dialog--header .dialog-close-btn .el-icon { font-size: 16px; color: #61666d; }
@media (max-width: 844px) {
    .login-dialog--header.el-dialog { width: calc(100vw - 24px) !important; max-width: calc(100vw - 24px); }
}
</style>
