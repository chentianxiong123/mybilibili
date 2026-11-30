<template>
    <div class="dialog">
        <div class="title">
            <span>{{ user.nickname }}</span>
            <div class="action-menu">
                <VPopover trigger="click" popStyle="padding-top: 10px; z-index: 1000;">
                    <template #reference>
                        <div class="more">
                            <i class="iconfont icon-gengduo"></i>
                        </div>
                    </template>
                    <template #content>
                    </template>
                </VPopover>
            </div>
        </div>
        <!-- 聊天记录组件 -->
        <MessageList :mid="mid"></MessageList>
        <!-- 发送框 -->
        <div class="send-box">
            <div class="row">
                <div class="space-margin emoji" ref="emoji">
                    <svg t="1702369380130" @click="emojiBoxShow = !emojiBoxShow" class="icon" title="表情" viewBox="0 0 1024 1024" version="1.1" xmlns="http://www.w3.org/2000/svg" p-id="4229" id="mx_n_1702369380130" width="24" height="24"><path d="M512 989.866667C249.173333 989.866667 34.133333 776.533333 34.133333 512 34.133333 249.173333 249.173333 34.133333 512 34.133333s477.866667 215.04 477.866667 477.866667c0 264.533333-215.04 477.866667-477.866667 477.866667z m0-904.533334C276.48 85.333333 85.333333 276.48 85.333333 512s191.146667 426.666667 426.666667 426.666667 426.666667-191.146667 426.666667-426.666667S747.52 85.333333 512 85.333333z" p-id="4230"></path><path d="M512 783.75822187c-136.53333333 0-191.14666667-107.40622187-192.96711147-111.0471104-3.64088853-9.10222187-3.64088853-18.2044448 1.8204448-27.30666667 5.46133333-7.28177813 14.5635552-12.74311147 23.66577814-12.74311146h338.60266666c9.10222187 0 18.2044448 5.46133333 23.66577707 12.74311146 5.46133333 7.28177813 5.46133333 18.2044448 1.8204448 27.30666667-5.46133333 3.64088853-60.07466667 111.04711147-196.608 111.0471104z m-112.8675552-96.4835552c23.66577813 20.02488853 60.07466667 41.87022187 112.8675552 41.87022187 52.79288853 0 89.20177813-21.84533333 112.8675552-41.87022187H399.1324448zM704.96711147 494.3075552c-7.28177813 0-14.5635552-1.8204448-20.0248896-7.28177706l-72.81777707-72.81777814c-10.92266667-10.92266667-10.92266667-27.30666667 0-38.22933333l72.81777707-72.81777813c10.92266667-10.92266667 27.30666667-10.92266667 38.22933333 0 10.92266667 10.92266667 10.92266667 27.30666667 0 38.22933333l-52.79288853 52.7928896 52.79288853 52.79288853c10.92266667 10.92266667 10.92266667 27.30666667 0 38.22933334-3.64088853 7.28177813-10.92266667 9.10222187-18.20444373 9.10222186zM319.03288853 494.3075552c-7.28177813 0-14.5635552-1.8204448-20.02488853-7.28177706-10.92266667-10.92266667-10.92266667-27.30666667 0-38.22933334l52.79288853-52.7928896-52.79288853-52.79288853c-10.92266667-10.92266667-10.92266667-27.30666667 0-38.22933333 10.92266667-10.92266667 27.30666667-10.92266667 38.22933333 0l72.81777814 72.81777813c10.92266667 10.92266667 10.92266667 27.30666667 0 38.22933333l-72.81777814 72.81777707c-3.64088853 3.64088853-10.92266667 5.46133333-18.2044448 5.46133333z" p-id="4231"></path></svg>
                    <!-- 表情选择组件 -->
                    <EmojiBox v-model:show="emojiBoxShow" @insertEmoji="insertEmoji"></EmojiBox>
                </div>
            </div>
            <!-- 自制输入框 可识别转换表情  -->
            <!-- 不建议复制，要的话一定要纯文本，否则会有奇怪的标签 -->
            <div class="input-box">
                <div ref="editor" class="core-style" contenteditable="true"
                    @input="handleInput"
                    @compositionstart="isComposite = true"
                    @compositionend="compositionend"
                    @click="(e) => handleEditorClick(e)"
                    @keydown="handleKeyDown"
                    @paste="handlePaste"
                    style="height: 60px;"
                ></div>
                <div class="indicator">
                    <span :class="{'too-much': input.length > 500}">{{ input.length }}</span>/<span>500</span>
                </div>
            </div>
            <div class="row right">
                <button class="btn-box send-btn" @click="sendMsg" :title="`enter 发送\nshift + enter 换行`">发送</button>
            </div>
        </div>
    </div>
</template>

<script lang="ts">
import VPopover from '@/components/site/popover/VPopover.vue';
import EmojiBox from '@/components/site/emoji/EmojiBox.vue';
import MessageList from '@/components/site/message/MessageList.vue';
import EmojiJson from '@/assets/site/json/emoji.json';
import { messageApi } from '@/api/message.ts';
import { ElMessage } from 'element-plus';

// 辅助函数，用于转义正则表达式中的特殊字符
function escapeRegExp(string) {
    return string.replace(/[.*+\-?^${}()|[\]\\]/g, '\\$&');
}

export default {
    name: 'WhisperDialog',
    data() {
        return {
            baseUrl: window.location.origin,
            mid: 0,     // 当前聊天的对象的uid
            // 当前聊天的对象的用户信息 这里只列出相关列用于页面挂载，挂载后会整个user更新
            user: {
                uid: null,
                nickname: null,
            },
            myId: null, // 暂存自己的uid 以便登录过期时可以发送离线请求
            emojiBoxShow: false,    // 表情框显示的双向绑定
            input: "",      // 保存输入的内容
            emojiMap: EmojiJson,    // 表情列表
            isComposite: false,     // 是否正在输入中文
            rangeOfEditor: null,    // 保存光标位置
        }
    },
    components: {
        VPopover,
        EmojiBox,
        MessageList,
    },
    methods: {
        ///////// 请求 /////////
        // 确保会话在 chatList 中（父页面异步拉取可能晚于本组件挂载，
        // 直接用 URL 进入时也可能缺失）。走适配层：命中返回旧形状 item，
        // 无会话返回占位 item（发送第一条消息时后端自动建会话）。
        // 注意：必须返回 store 里的 reactive 代理对象，不能返回 commit 前的
        // 原始对象——直接改原始对象不会触发视图更新（曾经标题空白的根因）
        async ensureChatItem() {
            const pick = () => this.$store.state.chatList.find(item => item.user.uid === this.mid);
            let item = pick();
            if (item) return item;
            try {
                const res = await this.$get(`/msg/chat/create/${this.mid}`);
                const got = res && res.data && res.data.data;
                if (got && got.user) {
                    this.$store.commit("updateChatList", [got]);
                    return pick();
                }
            } catch (e) {
                // 会话接口失败时走下面的本地占位，但保留日志便于排查
                console.warn('获取私信会话失败，使用本地占位:', e);
            }
            const placeholder = {
                user: { uid: this.mid, nickname: '', avatar_url: '', auth: 0 },
                chat: { unread: 0, userId: this.mid, id: 0 },
                detail: { more: true, list: [] },
                preview: '',
            };
            this.$store.commit("updateChatList", [placeholder]);
            return pick();
        },

        // 更新对方用户 以及缓存自己的id
        async updateUser() {
            const item = await this.ensureChatItem();
            this.user = item.user;
            this.myId = this.$store.state.user && this.$store.state.user.uid;
            // 占位会话没有昵称/头像时，用用户信息接口补标题
            if (!this.user.nickname) {
                try {
                    const res = await this.$get("/user/info/get-one", { params: { uid: this.mid } });
                    const u = res && res.data && res.data.data;
                    if (u) {
                        item.user.nickname = u.nickname || '';
                        item.user.avatar_url = u.avatar_url || '';
                        item.user.auth = u.auth || 0;
                        this.user = item.user;
                    }
                } catch (e) {
                    // 标题保持空白，不影响发消息
                }
            }
        },

        // 打开对话框即标已读（后端 PUT conversations/{id}，本地红点同步清零）
        async markRead() {
            const item = this.$store.state.chatList.find(i => i.user.uid === this.mid);
            if (!item || !item.chat || !item.chat.id || !item.chat.unread) return;
            item.chat.unread = 0;
            try {
                await messageApi.markConversationRead(item.chat.id);
            } catch (e) {
                // 本地已清零，后端失败不回滚
            }
        },

        // 发送消息（新后端 POST /message/send，receiverId 建会话，无需预创建）
        async sendMsg() {
            if (this.user.uid === this.$store.state.user.uid) {
                ElMessage.error("不能给自己发消息哦~");
                return;
            }
            if (this.input.length > 500) {
                ElMessage.error("字数超过限制");
                return;
            } else if (this.input.length === 0) {
                ElMessage.error("随便说点吧");
                return;
            }
            const content = this.input;
            let sent = null;
            try {
                const res = await messageApi.sendMessage({ receiverId: this.user.uid, content });
                if (res && res.code === 200) sent = res.data;
            } catch (e) {
                sent = null;
            }
            if (!sent) {
                ElMessage.error("发送失败，请稍后重试");
                return;
            }
            // 成功后本地推进消息（服务端已落库，无需等实时通道）
            let chatItem = this.$store.state.chatList.find(item => item.user.uid === this.user.uid);
            if (!chatItem) {
                chatItem = await this.ensureChatItem();
            }
            if (chatItem) {
                chatItem.detail.list.push({
                    id: sent.id,
                    userId: this.$store.state.user.uid,
                    content: sent.content,
                    withdraw: 0,
                    time: sent.created_at || String(Date.now()),
                });
                chatItem.preview = sent.content;
                // 首条消息建出了真实会话：用真 item（含 conversation id）替换占位，
                // 后续历史分页/标已读/删除会话才找得到后端会话
                if (!chatItem.chat.id) {
                    try {
                        const res = await this.$get(`/msg/chat/create/${this.user.uid}`);
                        const real = res && res.data && res.data.data;
                        if (real && real.user && real.chat && real.chat.id) {
                            const i = this.$store.state.chatList.findIndex(item => item.user.uid === this.user.uid);
                            real.detail.list = chatItem.detail.list;
                            real.preview = sent.content;
                            if (i !== -1) this.$store.state.chatList.splice(i, 1, real);
                        }
                    } catch (e) {
                        // 保持本地消息，不影响使用
                    }
                }
            }
            // 清空文本
            this.$refs.editor.innerHTML = '';
            this.input = "";
        },


        ///////// 事件 /////////
        // 初始化内容
        init() {
            // 清空文本
            this.$refs.editor.innerHTML = '';
            this.input = "";
            this.rangeOfEditor = null;
        },

        // 点击空白处关闭表情框
        handleOutsideClick(event) {
            const emoji = this.$refs.emoji;
            if (!emoji.contains(event.target)) {
                this.emojiBoxShow = false;
            }
        },

        // 处理输入事件 将图片的HTML换成表情代号
        handleInput() {
            if (this.isComposite) return;   // 如果正在输入拼音 就终止触发函数

            const editorContent = this.$refs.editor.innerHTML;
            let updatedContent = editorContent.toString();

            // 替换带有图片的HTML为表情代号
            for (var i = 0; i < this.emojiMap.length; i++) {
                const emojiCode = this.emojiMap[i].name;
                const emojiUrl = this.emojiMap[i].url;
                const emojiImgTag = `<img src="${emojiUrl}" alt="${emojiCode}" title="${emojiCode}" class="msg-input_emoji" contenteditable="false" draggable="false">`;
                const emojiImgTagCopy = `<img src="${this.baseUrl}${emojiUrl}" alt="${emojiCode}" title="${emojiCode}" class="msg-input_emoji" contenteditable="false" draggable="false" style="font-family: &quot;Harmony Font&quot;; font-size: 14px;">`;
                const emojiTmgTagCopy2 = `<img src="${this.baseUrl}${emojiUrl}" alt="${emojiCode}" title="${emojiCode}" class="msg-input_emoji" contenteditable="false" draggable="false" style="background-color: transparent; font-size: 14px; font-family: &quot;Harmony Font&quot;;">`;
                const emojiTmgTagCopy3 = `<img src="${emojiUrl}" alt="${emojiCode}" title="${emojiCode}" class="msg-input_emoji" contenteditable="false" draggable="false" style="background-color: transparent; font-size: 14px; font-family: &quot;Harmony Font&quot;;">`;
                // 全部替换
                updatedContent = updatedContent.replace(new RegExp(escapeRegExp(emojiImgTag), 'g'), emojiCode);
                updatedContent = updatedContent.replace(new RegExp(escapeRegExp(emojiImgTagCopy), 'g'), emojiCode);
                updatedContent = updatedContent.replace(new RegExp(escapeRegExp(emojiTmgTagCopy2), 'g'), emojiCode);
                updatedContent = updatedContent.replace(new RegExp(escapeRegExp(emojiTmgTagCopy3), 'g'), emojiCode);
            }

            // 替换隐藏的<span>标签 复制的内容可能会有携带 (不建议复制，要的话一定要纯文本，否则会有奇怪的标签)
            const spanStart = '<span style="background-color: transparent;">';
            const spanEnd = '</span>'
            const br = '<br>'
            const divStart = '<div>';
            const divEnd = '</div>';
            updatedContent = updatedContent.replace(new RegExp(escapeRegExp(spanStart), 'g'), '');
            updatedContent = updatedContent.replace(new RegExp(escapeRegExp(spanEnd), 'g'), '');
            updatedContent = updatedContent.replace(new RegExp(escapeRegExp(br), 'g'), '');
            updatedContent = updatedContent.replace(new RegExp(escapeRegExp(divStart), 'g'), '');
            updatedContent = updatedContent.replace(new RegExp(escapeRegExp(divEnd), 'g'), '');

            // 更新格式化后的 input 数据
            this.input = updatedContent;
            // console.log(this.input);
        },

        // 在光标位置插入表情代号
        insertEmoji(emoji) {
            // 构建图标元素
            const img = document.createElement('img');
            img.src = emoji.url;
            img.alt = emoji.name;
            img.title = emoji.name;
            img.classList.add("msg-input_emoji");
            img.contentEditable = false;
            img.draggable = false;
            // 如果从未点过文本框就设置光标位置到文本框
            if (!this.rangeOfEditor) {
                this.rangeOfEditor = new Range();
                this.rangeOfEditor.selectNodeContents(this.$refs.editor);
            }
            // 如果是选择模式
            if (!this.rangeOfEditor.collapsed)  {
                if (
                    this.rangeOfEditor.startContainer === this.rangeOfEditor.endContainer &&
                    this.rangeOfEditor.startContainer.nodeName === "#text" &&
                    this.rangeOfEditor.startOffset === 0 && 
                    this.rangeOfEditor.endOffset === this.rangeOfEditor.endContainer.length
                ) {
                    // 选中同一段文本的全部 删除该段文本元素
                    this.$refs.editor.removeChild(this.rangeOfEditor.endContainer);
                }
                else if (
                    this.rangeOfEditor.startContainer !== this.rangeOfEditor.endContainer &&
                    this.rangeOfEditor.startContainer.nodeName === "#text" &&
                    this.rangeOfEditor.endContainer.nodeName === "#text" &&
                    this.rangeOfEditor.startOffset === 0 && 
                    this.rangeOfEditor.endOffset === this.rangeOfEditor.endContainer.length
                ) {
                    // 选中不同两段文本之间的全部 删除该两段段文本之间的全部元素
                    const childNodesArray = Array.from(this.$refs.editor.childNodes);
                    const i = childNodesArray.indexOf(this.rangeOfEditor.startContainer);
                    const j = childNodesArray.indexOf(this.rangeOfEditor.endContainer);
                    for (var k = i; k <= j; k ++) {
                        this.$refs.editor.removeChild(this.$refs.editor.childNodes[i]);
                    }                    
                }
                else {
                    // 否则只删除选中内容
                    this.rangeOfEditor.deleteContents();
                }
            }
            // 此时有可能光标在一个文本元素中
            if (this.rangeOfEditor.endContainer.nodeName === "#text") {
                const childNodesArray = Array.from(this.$refs.editor.childNodes);
                const i = childNodesArray.indexOf(this.rangeOfEditor.endContainer);

                if (this.rangeOfEditor.endContainer.length === this.rangeOfEditor.endOffset) {
                    // 光标在文本末尾 设置光标到编辑器下文本域后边
                    let range = new Range();
                    range.selectNodeContents(this.$refs.editor);
                    range.setStart(this.$refs.editor, i + 1);
                    range.setEnd(this.$refs.editor, i + 1);
                    range.collapse(true);
                    this.rangeOfEditor = range;
                } else if (this.rangeOfEditor.endOffset === 0) {
                    // 光标在文本开头 设置光标到编辑器下文本域前边
                    let range = new Range();
                    range.selectNodeContents(this.$refs.editor);
                    range.setStart(this.$refs.editor, i);
                    range.setEnd(this.$refs.editor, i);
                    range.collapse(true);
                    this.rangeOfEditor = range;
                }
            }
            // 光标位置设置好后在这插入图标
            this.rangeOfEditor.insertNode(img);
            this.rangeOfEditor.collapse(false);     // 这个我也不知道为什么要设置false，但是true会出bug
            // 将焦点设置回输入框
            this.$refs.editor.focus();
            document.getSelection().removeAllRanges();
            document.getSelection().addRange(this.rangeOfEditor);
            // 触发input事件
            this.$refs.editor.dispatchEvent(new Event('input', { bubbles: true }));
        },

        // 点击输入框中表情 定位光标位置到表情前面
        handleEditorClick(event) {
            let target = event.target;
            if (target.tagName.toLowerCase() === "img") {
                let range = new Range();
                range.setStartBefore(target);
                range.collapse(true);
                document.getSelection().removeAllRanges();
                document.getSelection().addRange(range);
            }
        },

        async handlePaste(event) {
            event.preventDefault();
            try {
                const pastedText = await navigator.clipboard.readText();
                this.insertTextAtCursor(pastedText);
            } catch (error) {
                // console.error('Failed to read clipboard data:', error);
            }
        },

        insertTextAtCursor(text) {
            const selection = window.getSelection();
            const range = selection.getRangeAt(0);
            // 创建一个新的文本节点并插入到选区中
            const textNode = document.createTextNode(text);
            range.deleteContents();
            range.insertNode(textNode);
            // 将光标移动到插入文本的末尾
            range.setStartAfter(textNode);
            range.setEndAfter(textNode);
            selection.removeAllRanges();
            selection.addRange(range);
        },

        // 键盘按下按键的回调
        handleKeyDown(event) {
            // 检查是否按下了 Shift 键
            const isShiftPressed = event.shiftKey;
            // 检查是否按下的是回车键
            if (event.key === 'Enter' && !isShiftPressed) {
                // 阻止默认行为，即防止单按回车键换行
                event.preventDefault();
                // 发送
                this.sendMsg();
            }
            // 判断退格键 如果前面是个表情就删掉这个表情
            else if (event.key === 'Backspace') {
                const rangeAt = document.getSelection().getRangeAt(0);
                const startContainer = rangeAt.startContainer;
                const endContainer = rangeAt.endContainer;
                if (startContainer.nodeName === "DIV" &&
                    endContainer.nodeName === "DIV" &&
                    rangeAt.collapsed &&
                    rangeAt.startOffset > 0 &&
                    this.$refs.editor.childNodes[rangeAt.startOffset - 1].nodeName === "IMG"
                ) {
                    event.preventDefault();
                    this.$refs.editor.removeChild(this.$refs.editor.childNodes[rangeAt.startOffset - 1]);   // 删除前面的表情
                    // 触发input事件
                    this.$refs.editor.dispatchEvent(new Event('input', { bubbles: true }));
                }
            }
            // 判断删除键 如果后面是个表情就删掉这个表情
            else if (event.key === "Delete") {
                const rangeAt = document.getSelection().getRangeAt(0);
                const startContainer = rangeAt.startContainer;
                const endContainer = rangeAt.endContainer;
                if (startContainer.nodeName === "DIV" &&
                    endContainer.nodeName === "DIV" &&
                    rangeAt.collapsed &&
                    rangeAt.startOffset < this.$refs.editor.childNodes.length &&
                    this.$refs.editor.childNodes[rangeAt.startOffset].nodeName === "IMG"
                ) {
                    event.preventDefault();
                    this.$refs.editor.removeChild(this.$refs.editor.childNodes[rangeAt.startOffset]);   // 删除后面的表情
                    // 触发input事件
                    this.$refs.editor.dispatchEvent(new Event('input', { bubbles: true }));
                }
            }
        },

        // 中文输入完成
        compositionend() {
            this.isComposite = false;
            this.handleInput();
        },

        // 监听选择器变化 如果是在编辑文本框就更新光标位置
        selectionChange() {
            let selection = document.getSelection();
            if (selection.rangeCount > 0) {
                const range = selection.getRangeAt(0);
                if (this.$refs.editor.contains(range.commonAncestorContainer)) {
                    this.rangeOfEditor = range;
                }
            }
        },
    },
    async mounted() {
        this.mid = Number(this.$route.params.mid);
        await this.updateUser();
        await this.markRead();
        window.addEventListener("click", this.handleOutsideClick);
        document.addEventListener("selectionchange", this.selectionChange);
    },
    beforeUnmount() {
        window.removeEventListener("click", this.handleOutsideClick);
        document.removeEventListener("selectionchange", this.selectionChange);
    },
    watch: {
        // 监听路由变化打开对应聊天
        async "$route.path"() {
            this.mid = Number(this.$route.params.mid);
            if (!this.$route.params.mid) return;
            this.init();
            await this.updateUser();
            await this.markRead();
        }
    }
}
</script>

<style scoped>
.dialog {
    display: -webkit-box;
    display: -ms-flexbox;
    display: flex;
    -webkit-box-orient: vertical;
    -webkit-box-direction: normal;
    -ms-flex-direction: column;
    flex-direction: column;
    -webkit-box-align: stretch;
    -ms-flex-align: stretch;
    align-items: stretch;
    height: 100%;
}

.title {
    height: 36px;
    -ms-flex-negative: 0;
    flex-shrink: 0;
    display: -webkit-box;
    display: -ms-flexbox;
    display: flex;
    -webkit-box-pack: center;
    -ms-flex-pack: center;
    justify-content: center;
    -webkit-box-align: center;
    -ms-flex-align: center;
    align-items: center;
    border-bottom: 1px solid #e3e5e7;
    position: relative;
    text-align: center;
    color: #18191c;
}

.title span {
    font-size: 14px;
    line-height: 21px;
}

.action-menu {
    position: absolute;
    top: 6px;
    right: 0;
    z-index: 2;
}

.more {
    width: 24px;
    height: 24px;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    color: #999;
}

.send-box {
    height: 162px;
    border-top: 1px solid #d8d8d8;
    border-bottom-right-radius: 4px;
    background-color: #f4f5f7;
    -ms-flex-negative: 0;
    flex-shrink: 0;
    padding: 0 16px;
    position: relative;
    z-index: 2;
}

.row {
    height: 48px;
    display: -webkit-box;
    display: -ms-flexbox;
    display: flex;
    -webkit-box-orient: horizontal;
    -webkit-box-direction: normal;
    -ms-flex-direction: row;
    flex-direction: row;
    -webkit-box-align: center;
    -ms-flex-align: center;
    align-items: center;
}

.space-margin {
    margin-right: 16px;
}

.emoji {
    position: relative;
}

.emoji .icon {
    fill: #999;
    cursor: pointer;
}

.emoji .icon:hover {
    fill: var(--brand_pink);
}

.input-box {
    position: relative;
}

.core-style {
    width: 100%;
    min-height: 22px;
    max-height: 300px;
    letter-spacing: 1px;
    -webkit-box-sizing: border-box;
    box-sizing: border-box;
    white-space: pre-wrap;
    overflow-x: hidden;
    overflow-y: auto;
    color: #222;
    background-color: transparent;
    font-size: 14px;
    vertical-align: baseline;
    outline: none;
    line-height: normal;
    border-radius: 4px;
    word-break: break-word;
    word-wrap: break-word;
}

.core-style:hover, .core-style:focus, .core-style:active {
    background: transparent;
}

.core-style::-webkit-scrollbar {
    width: 8px;
    height: 8px;
    background-color: rgba(1,1,1,0);
}

.core-style::-webkit-scrollbar-thumb {
    background: #aaa;
    border-radius: 4px;
}

.indicator {
    color: #c0c0c0;
    position: absolute;
    bottom: -32px;
    right: 100px;
    padding: 1px;
    font-size: 12px;
}

.too-much {
    color: #f00;
}

.row {
    height: 48px;
    display: -webkit-box;
    display: -ms-flexbox;
    display: flex;
    -webkit-box-orient: horizontal;
    -webkit-box-direction: normal;
    -ms-flex-direction: row;
    flex-direction: row;
    -webkit-box-align: center;
    -ms-flex-align: center;
    align-items: center;
}

.row.right {
    -webkit-box-pack: end;
    -ms-flex-pack: end;
    justify-content: flex-end;
    height: 46px;
}

.btn-box {
    outline: none;
    cursor: pointer;
    margin: 0;
    position: relative;
    width: 90px;
    height: 32px;
    text-align: center;
    border: 1px solid #e3e5e7;
    font-size: 13px;
    line-height: 30px;
}

.send-btn {
    background-color: #fff;
    border-radius: 4px;
    color: #18191c;
}
</style>