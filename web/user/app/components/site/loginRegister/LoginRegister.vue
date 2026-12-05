<template>
    <div class="login-register">
        <!-- 主区（按真站未登录面板结构复刻） -->
        <div class="login-main">
        <!-- 左栏：二维码和扫码说明 -->
        <div class="login-brand">
            <div class="login-scan__title">扫描二维码登录</div>
            <div class="login-scan__qrcode">
                <img class="login-scan__qr-img" :src="qrImg" alt="扫码登录">
            </div>
            <div class="login-scan__txt">
                <p>请使用 <a href="https://app.bilibili.com/" target="_blank" rel="noopener noreferrer">哔哩哔哩客户端</a></p>
                <p>扫码登录或扫码下载APP</p>
            </div>
        </div>

        <!-- 中分隔线（对齐 B站 .main__middle-line） -->
        <div class="login-divider"></div>

        <!-- 右栏：表单区（对齐 B站 .main__right） -->
        <div class="login-panel">
        <!-- 登录 -->
        <div v-if="dialogMode === 'login'" class="login-form">
            <!-- 登录方式 tab 栏（对齐 B站 .tabs_wp：18px #9499a0 500，分隔线 1×20 #ddd） -->
            <div class="tabs_wp">
                <div :class="{ tab_active: loginMode === 'password' }" @click="loginMode = 'password'">密码登录</div>
                <div></div>
                <div :class="{ tab_active: loginMode === 'sms' }" @click="loginMode = 'sms'">短信登录</div>
            </div>

            <!-- 验证码登录 tab 暂时注释 ↓
            <div class="login-tabs">
                <span :class="{ active: loginMode === 'password' }" @click="loginMode = 'password'">密码登录</span>
                <span :class="{ active: loginMode === 'email_code' }" @click="loginMode = 'email_code'">验证码登录</span>
            </div>
            -->

            <div v-if="loginMode === 'password'" class="login-fields">
                <div class="login-field">
                    <span>账号</span>
                    <el-input
                        v-model="loginForm.username"
                        class="input"
                        placeholder="请输入账号"
                        clearable
                        @keydown.enter.stop="handleLogin"
                    />
                </div>
                <div class="login-field login-field--password">
                    <span>密码</span>
                    <el-input
                        v-model="loginForm.password"
                        class="input"
                        type="password"
                        placeholder="请输入密码"
                        show-password
                        @keydown.enter.stop="handleLogin"
                    />
                    <button class="login-forgot" type="button" @click="this.$router.push('/forgot-password')">忘记密码？</button>
                </div>
            </div>

            <div v-else class="sms-form" @keydown.esc.stop="smsCountryOpen = false">
                <div class="login-fields sms-fields">
                    <div class="login-field sms-phone-field">
                        <button class="sms-country-code" type="button" aria-label="选择电话区号" :aria-expanded="smsCountryOpen" @click="smsCountryOpen = !smsCountryOpen">+{{ smsCountry.code }}<i class="sms-country-arrow"></i></button>
                        <el-input
                            v-model="smsForm.phone"
                            class="input"
                            type="tel"
                            placeholder="请输入手机号"
                            maxlength="15"
                            inputmode="numeric"
                            autocomplete="tel"
                            @input="smsForm.phone = smsForm.phone.replace(/\D/g, '')"
                            @keydown.enter.stop="handleSmsLogin"
                        />
                        <button class="sms-send-code" :class="{ 'is-inactive': !smsForm.phone }" type="button" @click="handleSendSmsCode">获取验证码</button>
                    </div>
                    <div class="login-field sms-code-field">
                        <span>验证码</span>
                        <el-input
                            v-model="smsForm.code"
                            class="input"
                            placeholder="请输入验证码"
                            maxlength="6"
                            inputmode="numeric"
                            autocomplete="one-time-code"
                            @input="smsForm.code = smsForm.code.replace(/\D/g, '')"
                            @keydown.enter.stop="handleSmsLogin"
                        />
                    </div>
                </div>
                <div v-if="smsCountryOpen" class="sms-country-menu">
                    <button v-for="country in smsCountries" :key="country.name + country.code" class="sms-country-option" :class="{ selected: smsCountry === country }" type="button" @click="smsCountry = country; smsCountryOpen = false">
                        <span>{{ country.name }}</span><span>+{{ country.code }}</span>
                    </button>
                </div>
            </div>

            <!-- 邮箱验证码登录区 暂时注释 ↓
            <el-input
                v-if="loginMode === 'email_code'"
                v-model="emailLoginForm.email"
                class="input"
                type="email"
                placeholder="请输入邮箱"
                :prefix-icon="Message"
                clearable
                @keydown.enter="handleEmailLogin"
            />

            <div v-if="loginMode === 'email_code'" class="email-code-row">
                <el-input
                    v-model="emailLoginForm.emailCode"
                    class="input"
                    placeholder="邮箱验证码"
                    :prefix-icon="Message"
                    clearable
                    @keydown.enter="handleEmailLogin"
                />
                <el-button
                    type="primary"
                    :disabled="emailSent && emailCountdown > 0"
                    :loading="sendEmailLoading"
                    @click="handleSendEmailCode"
                >
                    {{ emailCountdown > 0 ? emailCountdown + 's' : '发送验证码' }}
                </el-button>
            </div>
            注释 ↑ -->

            <el-input
                v-if="twoFactorRequired && loginMode === 'password'"
                v-model="twoFactorCode"
                class="input"
                placeholder="动态验证码（6 位）或恢复码"
                maxlength="20"
                @keydown.enter.stop="handleLogin()"
            />
            <div class="login-button-row" :class="{ 'login-button-row--sms': loginMode === 'sms' }">
                <button v-if="loginMode === 'password'" class="login-register-button" type="button" @click="switchToRegister">注册</button>
                <button class="submit" type="button" @click="loginMode === 'sms' ? handleSmsLogin() : handleLogin()">{{ loginMode === 'sms' ? '登录/注册' : '登录' }}</button>
            </div>

            <!-- 其他登录方式（对齐 B站：按钮下方紧跟第三方登录区，标题13px #999 mb12 + 三图标28×28） -->
            <div class="third-party-login-wrapper">
                <div class="title">其他方式登录</div>
                <div class="sns">
                    <div class="sns__item" v-for="sns in snsIcons" :key="sns.name">
                        <img class="sns__icon" :src="sns.img" :alt="sns.name">
                        <span class="sns__name">{{ sns.name }}</span>
                    </div>
                </div>
            </div>

            <div class="switch-mode">
                <span>还没有账号？</span>
                <span class="switch-btn" @click="switchToRegister">立即注册</span>
            </div>
            <div class="form-actions">
                <el-checkbox v-model="loginForm.rememberMe">记住我</el-checkbox>
                <el-button link class="forget-password" @click="this.$router.push('/forgot-password')">忘记密码？</el-button>
            </div>
        </div>

        <!-- 注册 -->
        <div v-if="dialogMode === 'register'">
            <div class="register-title">注册</div>
            <el-input
                v-model="registerForm.username"
                class="input"
                placeholder="用户名（3-20个字符）"
                :prefix-icon="User"
                clearable
                @keydown.enter.stop="handleRegister"
            />
            <!-- 注册邮箱验证码区 暂时注释 ↓
            <el-input
                v-model="registerForm.email"
                class="input"
                type="email"
                placeholder="请输入邮箱"
                :prefix-icon="Message"
                clearable
                @keydown.enter.stop="handleRegister"
            />
            <div class="email-code-row">
                <el-input
                    v-model="registerForm.emailCode"
                    class="input"
                    placeholder="邮箱验证码"
                    :prefix-icon="Message"
                    clearable
                    @keydown.enter.stop="handleRegister"
                />
                <el-button
                    type="primary"
                    :disabled="registerEmailSent && registerEmailCountdown > 0"
                    :loading="sendRegisterEmailLoading"
                    @click="handleSendRegisterEmailCode"
                >
                    {{ registerEmailCountdown > 0 ? registerEmailCountdown + 's' : '发送验证码' }}
                </el-button>
            </div>
            注释 ↑ -->
            <el-input
                v-model="registerForm.password"
                class="input"
                type="password"
                placeholder="密码（包含大小写字母和数字）"
                :prefix-icon="Lock"
                show-password
                @keydown.enter.stop="handleRegister"
            />
            <el-input
                v-model="registerForm.confirmPassword"
                class="input"
                type="password"
                placeholder="请确认密码"
                :prefix-icon="Lock"
                show-password
                @keydown.enter.stop="handleRegister"
            />
            <el-checkbox v-model="registerForm.agreeTerms" class="agree-terms">
                我已阅读并同意<span class="link">《用户协议》</span>和<span class="link">《隐私政策》</span>
            </el-checkbox>
            <div class="submit" @click="handleRegister">注册</div>
            <div class="switch-mode">
                <span>已有账号？</span>
                <span class="switch-btn" @click="switchToLogin">立即登录</span>
            </div>
        </div>
        </div><!-- /.login-panel -->
        </div><!-- /.login-main -->

        <!-- 通栏协议区 -->
        <div class="login-protocol">
            <p>未注册过哔哩哔哩的手机号，我们将自动帮你注册账号</p>
            <p>登录或完成注册即代表你同意<a class="clickable" href="https://www.bilibili.com/protocal/licence.html" target="_blank" rel="noopener noreferrer">用户协议</a><span>和</span><a class="clickable" href="https://www.bilibili.com/blackboard/privacy-pc.html" target="_blank" rel="noopener noreferrer">隐私政策</a></p>
        </div>
    </div>
</template>

<script lang="ts">
import { ElMessage } from 'element-plus';
import { User, Lock, Message, VideoPlay } from '@element-plus/icons-vue';
// captchaApi / emailCodeApi 暂时注释：验证码、邮箱验证码功能已关闭
import { userApi } from '@/api/client';
import { setAuthSession } from '@/utils/auth';
import { smsCountries } from './smsCountries';
// 二维码静态资源（从 B站 passport 快照抠出的真实 140×140 二维码图，像素级对齐用）
import qrImg from '@/assets/site/img/login-qr.png';
// 第三方登录图标（从 B站 passport 快照抠出的真实图标）
import snsWechat from '@/assets/site/img/sns-wechat.png';
import snsWeibo from '@/assets/site/img/sns-weibo.png';
import snsQq from '@/assets/site/img/sns-qq.png';

export default {
    name: "LoginRegister",
    components: { User, Lock, Message, VideoPlay },
    data() {
        return {
            qrImg,
            snsIcons: [
                { name: '微信登录', img: snsWechat },
                { name: '微博登录', img: snsWeibo },
                { name: 'QQ登录', img: snsQq },
            ],
            dialogMode: 'login',
            loginMode: 'password',
            loginForm: {
                username: "",
                password: "",
                rememberMe: false
            },
            smsCountries,
            smsCountry: smsCountries[0]!,
            smsCountryOpen: false,
            smsForm: {
                phone: "",
                code: "",
            },
            twoFactorRequired: false,
            twoFactorCode: "",
            emailLoginForm: {
                email: "",
                emailCode: ""
            },
            registerForm: {
                username: "",
                email: "",
                emailCode: "",
                password: "",
                confirmPassword: "",
                agreeTerms: false
            },
            sendEmailLoading: false,
            emailSent: false,
            emailCountdown: 0,
            sendRegisterEmailLoading: false,
            registerEmailSent: false,
            registerEmailCountdown: 0,
            loading: false,
        }
    },
    mounted() {
        document.addEventListener('keydown', this.handleKeyboard);
        document.addEventListener('click', this.handleOutsideClick);
    },
    beforeUnmount() {
        document.removeEventListener('keydown', this.handleKeyboard);
        document.removeEventListener('click', this.handleOutsideClick);
    },
    methods: {
        handleOutsideClick(event: MouseEvent) {
            if (!(event.target instanceof Element) || !event.target.closest('.sms-form')) this.smsCountryOpen = false
        },
        isSmsPhoneValid() {
            const phone = this.smsForm.phone.trim()
            return this.smsCountry.code === '86' ? /^1[3-9]\d{9}$/.test(phone) : /^\d{5,15}$/.test(phone)
        },
        // 监听键盘回车触发登录
        handleKeyboard(event: any) {
            if (event.keyCode !== 13) return
            if (event.target instanceof Element && event.target.closest('button, a')) return
            if (this.dialogMode === 'login') {
                this.loginMode === 'sms' ? this.handleSmsLogin() : this.handleLogin()
            } else {
                this.handleRegister()
            }
        },

        // ================= 验证码 / 邮箱验证码功能暂时注释 ↓ =================
        // loadCaptcha() {
        //     this.captchaLoading = true
        //     captchaApi.newCaptcha().then((res: any) => {
        //         if (res.code === 200) {
        //             this.loginCaptchaId = res.data.captchaId
        //             this.loginCaptchaQuestion = res.data.question
        //             this.loginCaptchaAnswer = ''
        //         }
        //     }).finally(() => { this.captchaLoading = false })
        // },
        // loadRegisterCaptcha() {
        //     this.registerCaptchaLoading = true
        //     captchaApi.newCaptcha().then((res: any) => {
        //         if (res.code === 200) {
        //             this.registerCaptchaId = res.data.captchaId
        //             this.registerCaptchaQuestion = res.data.question
        //             this.registerCaptchaAnswer = ''
        //         }
        //     }).finally(() => { this.registerCaptchaLoading = false })
        // },

        // handleSendEmailCode() { ... 邮箱登录验证码发送 }
        // handleSendRegisterEmailCode() { ... 注册邮箱验证码发送 }

        // handleEmailLogin() { ... 邮箱验证码登录 }
        // ================= 注释 ↑ =================

        // ==== 登录 (密码直连) ====
        handleLogin() {
            if (!this.loginForm.username.trim()) { ElMessage.error('请输入用户名/邮箱'); return }
            if (!this.loginForm.password) { ElMessage.error('请输入密码'); return }
            this.doLogin(userApi.login(this.loginForm.username, this.loginForm.password, "password", "", "", this.twoFactorCode || undefined))
        },

        handleSendSmsCode() {
            if (!this.isSmsPhoneValid()) {
                ElMessage.error('请输入正确的手机号')
                return
            }
            ElMessage.warning('短信验证码服务暂未接入，请使用密码登录')
        },

        handleSmsLogin() {
            if (!this.isSmsPhoneValid()) {
                ElMessage.error('请输入正确的手机号')
                return
            }
            if (!/^\d{6}$/.test(this.smsForm.code.trim())) {
                ElMessage.error('请输入6位短信验证码')
                return
            }
            ElMessage.warning('短信登录服务暂未接入，请使用密码登录')
        },

        // ==== 注册 (直连) ====
        handleRegister() {
            if (!this.registerForm.username.trim() || this.registerForm.username.length < 3) { ElMessage.error('用户名至少 3 个字符'); return }
            if (!/^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)[a-zA-Z\d_]{6,20}$/.test(this.registerForm.password || '')) { ElMessage.error('密码必须包含大小写字母和数字（6-20位）'); return }
            if (this.registerForm.password !== this.registerForm.confirmPassword) { ElMessage.error('两次输入的密码不一致'); return }
            if (!this.registerForm.agreeTerms) { ElMessage.error('请阅读并同意用户协议和隐私政策'); return }
            this.loading = true
            userApi.register({
                username: this.registerForm.username,
                email: this.registerForm.email || '',
                emailCode: this.registerForm.emailCode || '',
                password: this.registerForm.password
            }).then((response: any) => {
                if (response.code === 200) {
                    ElMessage.success('注册成功，请登录')
                    this.switchToLogin()
                } else {
                    ElMessage.error(response.message || '注册失败')
                }
            }).catch(() => {
                ElMessage.error('注册失败，请检查输入信息')
            }).finally(() => { this.loading = false })
        },

        // ==== 内部 ====
        doLogin(promise: any) {
            this.loading = true
            promise.then((response: any) => {
                const body = response.data || {}
                if (body.code === 403 && String(body.message || '').includes('2fa')) {
                    this.twoFactorRequired = true
                    ElMessage.warning('请输入动态验证码（Authenticator 6 位码或恢复码）')
                    return
                }
                if (response.code === 200) {
                    const data = response.data || {}
                    // 凭证已由服务端写进 HttpOnly cookie，客户端只保留展示信息
                    setAuthSession({
                        user: data.user || data
                    })
                    this.$store.commit("updateUser", data.user || data)
                    this.$store.commit("updateIsLogin", true)
                    this.twoFactorRequired = false
                    this.$emit("loginSuccess")
                    ElMessage.success('登录成功')
                    window.location.reload()
                } else {
                    ElMessage.error(response.message || '登录失败')
                }
            }).catch(() => {
                ElMessage.error('登录失败，请检查用户名和密码')
            }).finally(() => { this.loading = false })
        },

        switchToRegister() {
            this.dialogMode = 'register'
        },
        switchToLogin() {
            this.dialogMode = 'login'
            this.loginMode = 'password'
            this.registerForm.username = ''
            this.registerForm.email = ''
            this.registerForm.emailCode = ''
            this.registerForm.password = ''
            this.registerForm.confirmPassword = ''
            this.registerForm.agreeTerms = false
        },
    }
}
</script>

<style scoped>
/* 外层：按未登录登录面板实测 820×460 还原。 */
.login-register {
    display: block;
    width: 820px;
    height: 460px;
    box-sizing: border-box;
    padding: 50px 58px 30px;
    background: #fff;
}

/* 主区：x=368、y=320，宽704、高292。 */
.login-main {
    display: flex;
    align-items: flex-start;
    width: 704px;
    height: 292px;
    box-sizing: border-box;
}

/* 左栏扫码登录区 */
.login-brand {
    flex: 0 0 214px;
    display: flex;
    flex-direction: column;
    align-items: center;
    box-sizing: border-box;
}
.login-scan__title {
    height: 16px;
    line-height: 16px;
    margin-bottom: 33px;
    color: #505050;
    font-size: 18px;
    font-weight: 500;
}

/* 真站二维码图片占160×160。 */
.login-scan__qrcode {
    box-sizing: border-box;
    width: 160px;
    height: 160px;
    position: relative;
}
.login-scan__qr-img {
    width: 160px;
    height: 160px;
    display: block;
}
/* 扫码文案区 */
.login-scan__txt {
    width: 214px;
    margin-top: 24px;
    height: 38px;
    box-sizing: border-box;
}
.login-scan__txt p {
    text-align: center;
    color: #505050;
    font-size: 13px;
    font-weight: 400;
    line-height: 19px;
    margin: 0;
    height: 19px;
}
.login-scan__txt a { color: #00aeec; text-decoration: none; }

/* 中分隔线 */
.login-divider {
    flex: 0 0 1px;
    width: 1px;
    background: #e3e5e7;
    margin: 43px 45px 0;
    align-self: flex-start;
    height: 228px;
}

/* 右栏表单区 */
.login-panel {
    flex: 0 0 400px;
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    padding: 0;
    box-sizing: border-box;
}
.login-form, .login-panel > div { width: 400px; box-sizing: border-box; }

/* 登录方式 tab 栏 */
.tabs_wp {
    align-items: center;
    justify-content: center; /* tab内容居中，对齐 B站 tabs_wp 中心≈表单中心 */
    height: 20px;
    width: 100%; /* 撑满表单，否则父容器 align-items:flex-start 收缩宽度 */
    margin: 0 auto 24px;
    display: flex;
}
.tabs_wp div {
    color: #505050;
    font-size: 18px;
    font-style: normal;
    font-weight: 500;
    line-height: 20px;
}
.tabs_wp div:nth-child(odd) { cursor: pointer; min-width: 72px; text-align: center; }
.tabs_wp div:nth-child(2n) { background: #e3e5e7; width: 1px; height: 20px; margin: auto 21px; }
.tabs_wp div.tab_active { color: #4fa5d9; }

/* 其他登录方式 */
.third-party-login-wrapper {
    margin: 24px auto 0;
    width: 210px;
}
.third-party-login-wrapper .title {
    text-align: center;
    color: #999;
    margin-bottom: 12px;
    font-size: 13px;
    line-height: 16px;
}
.third-party-login-wrapper .sns {
    justify-content: center;
    align-items: flex-start;
    display: flex;
}
.third-party-login-wrapper .sns__item {
    box-sizing: border-box;
    cursor: pointer;
    flex-direction: column;
    align-items: center;
    width: 70px;
    padding: 0 2px;
    display: flex;
}
.third-party-login-wrapper .sns__icon {
    width: 28px;
    height: 28px;
    margin-bottom: 2px;
    display: block;
}
.third-party-login-wrapper .sns__name {
    text-align: center;
    font-size: 12px;
    line-height: 16px;
    color: #61666d;
}

.dialog-logo { display: none; }

.login-tabs {
    display: flex;
    gap: 20px;
    margin-bottom: 18px;
    border-bottom: 2px solid #eee;
}

.login-tabs span {
    padding-bottom: 8px;
    color: #999;
    cursor: pointer;
    font-size: 14px;
}

.login-tabs span.active {
    color: #00a1d6;
    border-bottom: 2px solid #00a1d6;
}

.register-title {
    font-size: 18px;
    font-weight: 600;
    color: #18191c;
    margin-top: 44px; /* 补偿 panel padding-top 48→4：注册无 tab 栏，保持标题落 y150 */
    margin-bottom: 16px;
    text-align: center;
}

/* 输入框（对齐 B站 .form__item 44 高 + .tab__form 边框 #e3e5e7） */
.input {
    margin-bottom: 0;
    width: 100%;
}

.login-fields {
    width: 400px;
    height: 90px;
    overflow: hidden;
    border: 1px solid #e3e5e7;
    border-radius: 8px;
    box-sizing: border-box;
}
.login-field {
    display: flex;
    align-items: center;
    width: 100%;
    height: 44px;
    padding: 0 20px;
    box-sizing: border-box;
    color: #212121;
    font-size: 14px;
    line-height: 20px;
}
.login-field--password { position: relative; top: 1px; border-top: 1px solid #e3e5e7; }
.login-field > span { flex: 0 0 28px; }
.login-field .input { flex: 1 1 auto; width: 0; margin-left: 20px; }
.login-forgot {
    flex: 0 0 auto;
    padding: 0;
    margin-left: 10px;
    border: 0;
    background: transparent;
    color: #00a1d6;
    font: inherit;
    cursor: pointer;
}
.login-field .input /deep/ .el-input__wrapper {
    height: 20px;
    padding: 0;
    box-shadow: none;
}
.login-field .input /deep/ .el-input__wrapper:hover,
.login-field .input /deep/ .el-input__wrapper.is-focus { box-shadow: none; }
.login-field .input /deep/ .el-input__inner { font-size: 14px; }

.sms-form { position: relative; }
.sms-phone-field { padding-right: 0; }
.sms-country-code {
    display: inline-flex;
    flex: 0 0 42px;
    align-items: center;
    justify-content: space-between;
    padding: 0;
    border: 0;
    background: transparent;
    color: #212121;
    font: inherit;
    cursor: pointer;
}
.sms-country-arrow {
    width: 6px;
    height: 6px;
    border-right: 1px solid #9499a0;
    border-bottom: 1px solid #9499a0;
    transform: rotate(45deg) translateY(-2px);
}
.sms-code-field { position: relative; top: 1px; border-top: 1px solid #e3e5e7; }
.sms-code-field > span { flex-basis: 42px; }
.sms-send-code {
    position: relative;
    flex: 0 0 119px;
    padding: 0;
    height: 20px;
    border: 0;
    background: transparent;
    color: #00a1d6;
    font: inherit;
    white-space: nowrap;
    cursor: pointer;
}
.sms-send-code::before {
    content: '';
    position: absolute;
    left: 0;
    top: -3px;
    width: 1px;
    height: 26px;
    background: #e3e5e7;
}
.sms-send-code.is-inactive { color: #c9ccd0; }
.login-button-row.login-button-row--sms { justify-content: center; }
.login-button-row--sms .submit { width: 194px; }
.sms-country-menu {
    position: absolute;
    z-index: 2;
    top: 46px;
    left: 0;
    width: 220px;
    height: 200px;
    padding: 6px 0;
    overflow-y: auto;
    border: 1px solid #e3e5e7;
    border-radius: 8px;
    background: #fff;
    box-sizing: border-box;
    box-shadow: 0 0 30px #0000001a;
}
.sms-country-option {
    display: flex;
    justify-content: space-between;
    width: 100%;
    padding: 6px 12px;
    height: 32px;
    border: 0;
    background: #fff;
    color: #18191c;
    font: inherit;
    font-size: 14px;
    text-align: left;
    cursor: pointer;
}
.sms-country-option:hover { background: #f1f2f3; }
.sms-country-option.selected { color: #00aeec; }

.input /deep/ .el-input__wrapper {
    border-radius: 0;
    height: 44px;
    padding: 12px 20px;
    box-shadow: 0 0 0 1px #e3e5e7 inset;
    background: transparent;
}

.input /deep/ .el-input__wrapper:hover { box-shadow: 0 0 0 1px #c9ccd0 inset; }

.input /deep/ .el-input__inner {
    font-size: 14px;
    font-weight: 400;
    height: 20px;
    line-height: 20px;
    color: #18191c;
}

.input /deep/ .el-input__inner::placeholder { color: #c9ccd0; }

/* 表单框整体圆角（对齐 .tab__form radius 8 + 输入项分隔线） */
.login-form .input:first-of-type /deep/ .el-input__wrapper { border-radius: 8px 8px 0 0; }
.login-form .input:nth-of-type(2) /deep/ .el-input__wrapper { border-radius: 0 0 8px 8px; }

.login-form .switch-mode,
.login-form .form-actions { display: none; }

.captcha-row {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 14px;
}

.captcha-row .input {
    margin-bottom: 0;
    flex: 1;
}

.captcha-question {
    min-width: 84px;
    white-space: nowrap;
    font-size: 13px;
    color: #61666d;
}

.captcha-question.loading {
    color: #9499a0;
}

.email-code-row {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 12px;
}

.email-code-row .input {
    margin-bottom: 0;
    flex: 1;
}

/* 记住我/忘记密码（对齐 B站 .login-protocol 区 margin-top） */
.form-actions {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-top: 12px;
    margin-bottom: 0;
    font-size: 12px;
}

.forget-password {
    color: #00a1d6;
    padding: 0;
    font-size: 12px;
}

.agree-terms {
    font-size: 12px;
    color: #9499a0;
    margin-top: 12px;
    margin-bottom: 0;
}

.link {
    color: #00a1d6;
    text-decoration: none;
}

/* 登录/注册按钮 */
.submit {
    border: 0;
    color: #fff;
    width: 194px;
    height: 40px;
    line-height: 40px;
    border-radius: 8px;
    background-color: #00aeec;
    text-align: center;
    padding: 0;
    font-size: 14px;
    font-weight: 400;
    cursor: pointer;
    transition: all 0.2s;
    margin-top: 0;
    box-sizing: border-box;
}

.login-button-row {
    display: flex;
    justify-content: space-between;
    width: 400px;
    height: 40px;
    margin-top: 20px;
}
.login-register-button {
    width: 194px;
    height: 40px;
    padding: 0;
    border: 1px solid #e3e5e7;
    border-radius: 8px;
    background: #fff;
    color: #18191c;
    font: inherit;
    cursor: pointer;
}

.submit:hover {
    background-color: #00aeec;
}

.switch-mode {
    display: flex;
    justify-content: center;
    align-items: center;
    gap: 8px;
    margin-top: 16px;
    font-size: 12px;
    color: #9499a0;
}

.switch-btn {
    color: #00a1d6;
    cursor: pointer;
}

/* 通栏协议区：距主区50px，居中宽620px。 */
.login-protocol {
    color: #999;
    width: 620px;
    margin: 50px auto 0;
    font-size: 13px;
    font-weight: 400;
    line-height: 19px;
}
.login-protocol p {
    display: flex;
    justify-content: center;
    margin: 0;
    line-height: 19px;
    height: 19px;
}
.login-protocol .clickable { color: #00a1d6; cursor: pointer; text-decoration: none; margin: 0 4px; }

@media (max-width: 600px) {
    .login-register { width: 100%; height: auto; padding: 48px 20px 24px; }
    .login-main { width: 100%; height: auto; justify-content: center; }
    .login-brand, .login-divider, .login-protocol { display: none; }
    .login-panel { width: 100%; flex: 0 0 100%; align-items: center; }
    .login-form, .login-panel > div { width: 100%; }
    .login-fields, .login-button-row { width: 100%; }
    .login-register-button, .submit { width: calc(50% - 6px); }
    .third-party-login-wrapper { margin-top: 24px; }
}
</style>
