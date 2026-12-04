<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { portalAdminApi } from '@/api/portal'

const kinds = [{ key: 'activity', label: '活动' }, { key: 'course', label: '课程' }, { key: 'rule', label: '社区规则' }, { key: 'announcement', label: '社区公告' }]
const kind = ref('activity')
const page = ref(1)
const total = ref(0)
const list = ref<any[]>([])
const loading = ref(false)
const error = ref('')
const visible = ref(false)
const saving = ref(false)
const tagsText = ref('')
const formRef = ref()
const defaults = () => ({ id: 0, kind: kind.value, title: '', summary: '', content: '', coverUrl: '', category: '', tags: [] as string[], manuscriptId: null as number | null, startsAt: null as string | null, endsAt: null as string | null, sortOrder: 0, published: false })
const form = reactive(defaults())
let requestVersion = 0
async function load() {
  const current = ++requestVersion
  loading.value = true
  error.value = ''
  try {
    const response = await portalAdminApi.list(kind.value, page.value)
    if (current !== requestVersion) return
    if (response.code !== 200 || !Array.isArray(response.data?.list)) throw new Error(response.message)
    list.value = response.data.list
    total.value = response.data.total
  } catch { if (current === requestVersion) { error.value = '内容加载失败'; list.value = []; total.value = 0 } }
  finally { if (current === requestVersion) loading.value = false }
}
async function changeKind() { page.value = 1; await load() }
function edit(row?: any) {
  const fresh = defaults()
  if (row) for (const key of Object.keys(fresh)) fresh[key] = row[key]
  Object.assign(form, fresh)
  tagsText.value = (form.tags || []).join('，')
  visible.value = true
}
async function save() {
  if (saving.value || !await formRef.value?.validate().catch(() => false)) return
  saving.value = true
  try {
    const payload = { ...form, tags: tagsText.value.split(/[,，]/).map(s => s.trim()).filter(Boolean), manuscriptId: form.manuscriptId || null }
    const response = await portalAdminApi.save(payload)
    if (response.code !== 200) throw new Error(response.message)
    visible.value = false
    ElMessage.success('已保存')
    await load()
  } catch (e: any) { ElMessage.error(e?.response?.data?.message || e?.message || '保存失败') }
  finally { saving.value = false }
}
onMounted(load)
</script>

<template>
  <div class="portal-admin">
    <header><div><h2>频道内容管理</h2><p>管理活动、免费课程、社区规则和公告。草稿与下架内容保留在列表中。</p></div><el-button type="primary" @click="edit()">新增内容</el-button></header>
    <el-tabs v-model="kind" @tab-change="changeKind"><el-tab-pane v-for="item in kinds" :key="item.key" :label="item.label" :name="item.key" /></el-tabs>
    <el-alert v-if="error" :title="error" type="error" :closable="false" show-icon><el-button link @click="load">重新加载</el-button></el-alert>
    <el-table v-loading="loading" :data="list" stripe empty-text="暂无内容，点击新增内容发布"><el-table-column prop="id" label="ID" width="80" /><el-table-column prop="title" label="标题" min-width="220" show-overflow-tooltip /><el-table-column prop="category" label="分类" width="160" /><el-table-column label="状态" width="110"><template #default="{ row }"><el-tag :type="row.published ? 'success' : 'info'">{{ row.published ? '已发布' : '草稿/下架' }}</el-tag></template></el-table-column><el-table-column prop="sortOrder" label="排序" width="90" /><el-table-column label="创建时间" width="180"><template #default="{ row }">{{ new Date(row.createdAt).toLocaleString() }}</template></el-table-column><el-table-column label="操作" width="90"><template #default="{ row }"><el-button link type="primary" @click="edit(row)">编辑</el-button></template></el-table-column></el-table>
    <el-pagination v-if="total > 20" v-model:current-page="page" :page-size="20" :total="total" layout="total, prev, pager, next" @current-change="load" />
    <el-dialog v-model="visible" :title="form.id ? '编辑内容' : '新增内容'" width="min(760px, 94vw)" :close-on-click-modal="false" destroy-on-close>
      <el-form ref="formRef" :model="form" label-width="110px">
        <el-form-item label="标题" prop="title" :rules="[{ required: true, message: '请输入标题', trigger: 'blur' }]"><el-input v-model="form.title" maxlength="120" show-word-limit /></el-form-item>
        <el-form-item label="分类"><el-input v-model="form.category" maxlength="40" placeholder="例如：公告、治理、通识科普" /></el-form-item>
        <el-form-item label="摘要"><el-input v-model="form.summary" type="textarea" :rows="2" maxlength="600" /></el-form-item>
        <el-form-item label="正文"><el-input v-model="form.content" type="textarea" :rows="8" maxlength="15000" placeholder="活动说明、课程介绍或社区规则（纯文本）" /></el-form-item>
        <el-form-item label="封面"><el-input v-model="form.coverUrl" placeholder="本站 /uploads/ 图片地址，可从图片管理复制" /></el-form-item>
        <el-form-item label="标签"><el-input v-model="tagsText" placeholder="逗号分隔，最多 8 个" /></el-form-item>
        <el-form-item v-if="form.kind === 'course'" label="关联稿件 ID"><el-input-number v-model="form.manuscriptId" :min="1" :precision="0" /><span class="field-note">发布课程必须关联本站已发布稿件，课程免费学习</span></el-form-item>
        <template v-if="form.kind === 'activity'"><el-form-item label="开始时间"><el-date-picker v-model="form.startsAt" type="datetime" value-format="YYYY-MM-DDTHH:mm:ssZ" placeholder="不限" /></el-form-item><el-form-item label="结束时间"><el-date-picker v-model="form.endsAt" type="datetime" value-format="YYYY-MM-DDTHH:mm:ssZ" placeholder="不限" /></el-form-item></template>
        <el-form-item label="排序"><el-input-number v-model="form.sortOrder" :precision="0" /><span class="field-note">越小越靠前</span></el-form-item>
        <el-form-item label="公开发布"><el-switch v-model="form.published" /><span class="field-note">关闭后前台隐藏，记录保留</span></el-form-item>
      </el-form>
      <template #footer><el-button @click="visible = false">取消</el-button><el-button type="primary" :loading="saving" @click="save">保存</el-button></template>
    </el-dialog>
  </div>
</template>

<style scoped>
.portal-admin { padding: 20px; }
header { display: flex; align-items: center; justify-content: space-between; gap: 20px; margin-bottom: 20px; }
h2 { font-size: 24px; margin: 0 0 8px; }
header p,.field-note { color: #909399; font-size: 13px; }
.field-note { margin-left: 12px; }
.el-pagination { margin-top: 20px; justify-content: flex-end; }
</style>
