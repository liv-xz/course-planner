<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Delete, Edit, Plus, Refresh } from '@element-plus/icons-vue'
import http from '../api/http'

const loading = ref(false)
const records = ref([])
const courses = ref([])
const semesters = ref([])

const dialogVisible = ref(false)
const editingId = ref(null)
const formRef = ref()
const form = reactive({
  course_id: null,
  score: '',
  semester: '',
  status: 1,
  credits: null,
})
const rules = {
  course_id: [{ required: true, message: '请选择课程', trigger: 'change' }],
  semester: [{ required: true, message: '请选择学期', trigger: 'change' }],
}

const statusText = { 0: '在读', 1: '通过', 2: '未通过' }
const statusType = { 0: 'info', 1: 'success', 2: 'danger' }

const summary = computed(() => {
  const passed = records.value.filter((r) => r.status === 1)
  return {
    total: records.value.length,
    passed: passed.length,
    credits: passed.reduce((s, r) => s + (r.credits || 0), 0),
  }
})

async function load() {
  loading.value = true
  try {
    records.value = await http.get('/records')
  } finally {
    loading.value = false
  }
}

async function loadBase() {
  const [c, s] = await Promise.all([
    http.get('/courses', { params: { page: 1, size: 200 } }),
    http.get('/semesters', { params: { page: 1, size: 100 } }),
  ])
  courses.value = c.list || []
  semesters.value = s.list || []
}

function resetForm() {
  Object.assign(form, {
    course_id: null,
    score: '',
    semester: '',
    status: 1,
    credits: null,
  })
}

function openCreate() {
  editingId.value = null
  resetForm()
  dialogVisible.value = true
}

function openEdit(row) {
  editingId.value = row.id
  Object.assign(form, {
    course_id: row.course_id,
    score: row.score === null || row.score === undefined ? '' : String(row.score),
    semester: row.semester || '',
    status: row.status,
    credits: row.credits,
  })
  dialogVisible.value = true
}

function onCourseChange(id) {
  const course = courses.value.find((c) => c.id === id)
  if (course) {
    form.credits = course.credits
  }
}

async function save() {
  await formRef.value.validate()
  const payload = {
    course_id: form.course_id,
    score: form.score === '' || form.score === null ? null : Number(form.score),
    semester: form.semester || null,
    status: Number(form.status),
    credits: form.credits === '' || form.credits === null ? null : Number(form.credits),
  }
  if (editingId.value) {
    await http.put(`/my/records/${editingId.value}`, payload)
    ElMessage.success('记录已更新')
  } else {
    await http.post('/my/records', payload)
    ElMessage.success('记录已添加')
  }
  dialogVisible.value = false
  await load()
}

async function remove(row) {
  try {
    await ElMessageBox.confirm(`确定删除「${row.course_name}」这条记录吗？`, '删除确认', { type: 'warning' })
    await http.delete(`/my/records/${row.id}`)
    ElMessage.success('删除成功')
    await load()
  } catch {
    // cancelled or handled
  }
}

onMounted(async () => {
  await Promise.all([load(), loadBase()])
})
</script>

<template>
  <div>
    <div class="toolbar">
      <div>
        <div class="panel-title">我的修读记录</div>
        <div class="muted">课程库由管理员维护，找不到课程请联系管理员补充。</div>
      </div>
      <div class="toolbar-left">
        <el-button :icon="Refresh" @click="load">刷新</el-button>
        <el-button type="primary" :icon="Plus" @click="openCreate">添加记录</el-button>
      </div>
    </div>

    <el-row :gutter="16" class="stat-row">
      <el-col :xs="24" :sm="8">
        <div class="stat-card">
          <div class="stat-label">记录数</div>
          <div class="stat-value">{{ summary.total }}</div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="8">
        <div class="stat-card">
          <div class="stat-label">通过课程</div>
          <div class="stat-value">{{ summary.passed }}</div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="8">
        <div class="stat-card">
          <div class="stat-label">已通过学分</div>
          <div class="stat-value">{{ summary.credits }}</div>
        </div>
      </el-col>
    </el-row>

    <el-card shadow="never" class="panel-card">
      <el-table v-loading="loading" :data="records" stripe>
        <el-table-column label="课程" min-width="240">
          <template #default="{ row }">{{ row.course_code }} {{ row.course_name }}</template>
        </el-table-column>
        <el-table-column prop="score" label="成绩" width="90" />
        <el-table-column prop="semester" label="学期" width="140" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="statusType[row.status]" effect="light">{{ statusText[row.status] }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="credits" label="学分" width="90" />
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button size="small" :icon="Edit" @click="openEdit(row)">编辑</el-button>
            <el-button size="small" type="danger" plain :icon="Delete" @click="remove(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <el-empty v-if="!loading && records.length === 0" description="还没有修读记录，点击右上角添加" />
    </el-card>

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑修读记录' : '添加修读记录'" width="560px">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="80px">
        <el-form-item label="课程" prop="course_id">
          <el-select
            v-model="form.course_id"
            filterable
            placeholder="搜索课程代码/名称"
            style="width: 100%"
            @change="onCourseChange"
          >
            <el-option
              v-for="c in courses"
              :key="c.id"
              :label="`${c.code} ${c.name}（${c.credits} 学分）`"
              :value="c.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="学期" prop="semester">
          <el-select v-model="form.semester" filterable placeholder="选择学期" style="width: 100%">
            <el-option
              v-for="s in semesters"
              :key="s.code"
              :label="`${s.code} · ${s.display_name}`"
              :value="s.code"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="成绩">
          <el-input
            v-model="form.score"
            type="number"
            placeholder="没有成绩可以留空"
            style="width: 180px"
          />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="form.status" style="width: 180px">
            <el-option label="在读" :value="0" />
            <el-option label="通过" :value="1" />
            <el-option label="未通过" :value="2" />
          </el-select>
        </el-form-item>
        <el-form-item label="学分">
          <el-input-number
            v-model="form.credits"
            :min="0"
            :max="20"
            :step="0.5"
            :precision="1"
            placeholder="默认课程学分"
            style="width: 180px"
          />
        </el-form-item>
        <el-alert
          type="info"
          :closable="false"
          show-icon
          title="只能从课程库选择课程；找不到课程请联系管理员补充课程库。"
        />
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>
