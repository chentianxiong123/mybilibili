<template>
    <div class="account-security">
        <div class="header">
            <span class="header-icon"></span>
            <span class="header-text">账号安全</span>
        </div>
        <div class="info-wrap">
            <div class="form-item password-input">
                <label class="form-item__label">邮箱:</label>
                <div class="form-item__content">
                    <el-input type="text" placeholder="注册邮箱" v-model="email" maxlength="100" />
                    <span class="code-btn" :class="{'enable': email !== '' && !sendingCode}" @click="sendCode">发送验证码</span>
                </div>
            </div>
            <div class="form-item password-input">
                <label class="form-item__label">验证码:</label>
                <div class="form-item__content">
                    <el-input type="text" placeholder="邮箱验证码" v-model="code" maxlength="20" />
                </div>
            </div>
            <div class="form-item password-input">
                <label class="form-item__label">新密码:</label>
                <div class="form-item__content">
                    <el-input type="password" show-password placeholder="设置新密码" v-model="newPassword" maxlength="50" />
                </div>
            </div>
            <div class="form-item password-input">
                <label class="form-item__label">确认密码:</label>
                <div class="form-item__content">
                    <el-input type="password" show-password placeholder="确认新密码" v-model="confirmPassword" maxlength="50" />
                </div>
            </div>
            <div class="form-item submit-btn">
                <div class="form-item__content">
                    <div class="padding-dom"></div>
                    <div class="btn-wrap">
                        <div class="btn" :class="{'enable': enable}" @click="submit">重置密码</div>
                    </div>
                    <div class="delete-wrap">
                        <span class="delete" @click="noPage">注销账号</span>
                    </div>
                </div>
            </div>
        </div>
        <!-- 双因素认证（TOTP） -->
        <div class="info-wrap twofa-wrap">
            <div class="form-item">
                <label class="form-item__label">双因素认证:</label>
                <div class="form-item__content">
                    <span class="twofa-status">{{ twofaEnabled ? '已启用' : '未启用' }}</span>
                    <span v-if="twofaAvailable && !twofaEnabled" class="btn small" @click="setup2FA">开启</span>
                    <span v-if="twofaEnabled" class="btn small" @click="disable2FA">关闭</span>
                </div>
            </div>
            <div v-if="twofaSecret" class="twofa-setup">
                <p>请用 Authenticator 扫描下方链接或手动输入密钥，然后输入 6 位动态码确认：</p>
                <p class="twofa-secret">{{ twofaSecret }}</p>
                <el-input v-model="twofaCode" placeholder="6 位动态码" maxlength="6" />
                <span class="btn small" @click="confirm2FA">确认开启</span>
            </div>
            <div v-if="recoveryCodes.length" class="twofa-recovery">
                <p>请妥善保存以下恢复码（仅显示一次）：</p>
                <code v-for="c in recoveryCodes" :key="c">{{ c }}</code>
            </div>
        </div>
    </div>
</template>

<script lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus';
import { EMAIL_CODE_ROUTE, PASSWORD_RESET_ROUTE, passwordFormError } from '@/api/accountRoutes';

export default {
    name: "AccountSecurity",
    data() {
        return {
            email: "",
            code: "",
            newPassword: "",
            confirmPassword: "",
            isLoading: false,
            sendingCode: false,
            twofaEnabled: false,
            twofaAvailable: false,
            twofaSecret: "",
            twofaCode: "",
            recoveryCodes: [],
        }
    },
    mounted() {
        this.load2FAStatus();
    },
    computed: {
        enable() {
            return this.email !== "" && this.code !== "" && this.newPassword !== "" && this.confirmPassword !== "";
        }
    },
    methods: {
        async sendCode() {
            if (!this.email || this.sendingCode) {
                ElMessage.warning("请先填写邮箱");
                return;
            }
            this.sendingCode = true;
            try {
                const res = await this.$post(EMAIL_CODE_ROUTE, { email: this.email });
                if (res && res.data && res.data.code === 200) {
                    ElMessage.success("验证码已发送，请查收邮件");
                } else {
                    ElMessage.error((res && res.data && res.data.message) || "验证码发送失败，请稍后重试");
                }
            } catch (e) {
                console.warn('发送邮箱验证码失败:', e);
                ElMessage.error("验证码发送失败，请稍后重试");
            } finally {
                this.sendingCode = false;
            }
        },

        async submit() {
            if (!this.enable || this.isLoading) return;
            // 两次密码不一致（或字段缺失）必须阻断提交（此前只提示不 return，仍然发了请求）
            const formError = passwordFormError({
                email: this.email,
                code: this.code,
                newPassword: this.newPassword,
                confirmPassword: this.confirmPassword,
            });
            if (formError) {
                ElMessage.warning(formError)
                return;
            }
            this.isLoading = true;
            try {
                // 后端没有 /user/password/update；真实路由是邮箱验证码重置
                const res = await this.$post(PASSWORD_RESET_ROUTE, {
                    email: this.email,
                    code: this.code,
                    newPassword: this.newPassword,
                });
                if (!res || !res.data || res.data.code !== 200) {
                    ElMessage.error((res && res.data && res.data.message) || "密码重置失败，请检查验证码");
                    return;
                }
                ElMessageBox.alert('你需要重新登录', '密码重置成功', {
                    confirmButtonText: '确认',
                    callback: () => {
                        this.$store.dispatch("logout");
                    },
                })
            } catch (e) {
                console.warn('重置密码失败:', e);
                ElMessage.error("密码重置失败，请稍后重试");
            } finally {
                this.isLoading = false;
            }
        },

        async load2FAStatus() {
            try {
                const res = await this.$get('/user/2fa/status');
                const data = res && res.data && res.data.data;
                if (data) {
                    this.twofaEnabled = !!data.enabled;
                    this.twofaAvailable = !!data.available;
                }
            } catch (e) { console.warn('读取 2FA 状态失败:', e); }
        },

        async setup2FA() {
            try {
                const res = await this.$post('/user/2fa/setup', {});
                const data = res && res.data && res.data.data;
                if (!data || res.data.code !== 200) {
                    ElMessage.error((res && res.data && res.data.message) || '开启失败');
                    return;
                }
                this.twofaSecret = data.secret;
                ElMessage.success('请用 Authenticator 添加后输入动态码确认');
            } catch (e) { console.warn('2FA setup 失败:', e); ElMessage.error('开启失败'); }
        },

        async confirm2FA() {
            if (!/^\d{6}$/.test(this.twofaCode)) { ElMessage.warning('请输入 6 位动态码'); return; }
            try {
                const res = await this.$post('/user/2fa/confirm', { code: this.twofaCode });
                const data = res && res.data && res.data.data;
                if (!data || res.data.code !== 200) {
                    ElMessage.error((res && res.data && res.data.message) || '确认失败');
                    return;
                }
                this.twofaEnabled = true;
                this.twofaSecret = "";
                this.twofaCode = "";
                this.recoveryCodes = data.recoveryCodes || [];
                ElMessage.success('双因素认证已启用，请保存恢复码');
            } catch (e) { console.warn('2FA confirm 失败:', e); ElMessage.error('确认失败'); }
        },

        async disable2FA() {
            try {
                const prompt = await ElMessageBox.prompt('请输入当前 6 位动态码以关闭双因素认证', '关闭 2FA', {
                    confirmButtonText: '确认关闭', cancelButtonText: '取消', inputPattern: /^\d{6}$/
                });
                const res = await this.$post('/user/2fa/disable', { code: prompt.value });
                if (res && res.data && res.data.code === 200) {
                    this.twofaEnabled = false;
                    this.recoveryCodes = [];
                    ElMessage.success('已关闭双因素认证');
                } else {
                    ElMessage.error((res && res.data && res.data.message) || '关闭失败');
                }
            } catch (e) { console.warn('2FA disable 失败:', e); }
        },

        noPage() {
            ElMessage.warning("该功能暂未开放");
        }
    }
}
</script>

<style scoped>
.header {
    height: 50px;
    padding-left: 30px;
    border-bottom: 1px solid #ddd;
}

.header-icon {
    float: left;
    width: 4px;
    height: 16px;
    margin-top: 17px;
    background-color: #00a1d6;
    border-radius: 4px;
}

.header-text {
    float: left;
    margin: 17px 0 0 5px;
    color: #00a1d6;
    font-size: 14px;
    cursor: default;
}

.info-wrap {
    padding: 40px 20px 0;
    position: relative;
}

.form-item {
    margin-bottom: 22px;
}

.password-input,
.submit-btn {
    float: left;
    width: 789px;
}

.form-item__label {
    vertical-align: middle;
    font-size: 14px;
    color: #606266;
    box-sizing: border-box;
    width: 260px;
    text-align: right;
    margin-right: 20px;
    float: left;
    line-height: 30px;
    padding: 0;
}

.form-item__content {
    line-height: 30px;
    position: relative;
    font-size: 14px;
}

.el-input {
    position: relative;
    font-size: 14px;
}

.code-btn {
    font-size: 12px;
    color: #99a2aa;
    cursor: default;
}

.code-btn.enable {
    color: #00a1d6;
    cursor: pointer;
}

.password-input .el-input {
    float: left;
    width: 225px;
    height: 30px;
    margin-right: 40px;
}

.password-input /deep/ .el-input__wrapper {
    padding: 0px 15px;
}

.padding-dom {
    width: 789px;
    height: 30px;
    border-bottom: 1px solid #e5e9ef;
    margin-bottom: 40px;
}

.btn-wrap, .delete-wrap {
    float: left;
    width: 789px;
    height: 36px;
    position: relative;
    margin-bottom: 20px;
}

.btn {
    height: 36px;
    width: 110px;
    border-radius: 4px;
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%,-50%);
    color: var(--text2);
    background: #ddd;
    text-align: center;
    line-height: 36px;
    cursor: default;
}

.btn.enable {
    cursor: pointer;
    background: #00a1d6;
    color: #fff;
}

.delete {
    font-size: 12px;
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%,-50%);
    color: var(--Pi6);
    cursor: pointer;
}

.delete:hover {
    text-decoration: underline;
    color: var(--Pi7);
}
</style>