<script setup>
import { computed, onMounted, ref } from 'vue'
import { Refresh } from '@element-plus/icons-vue'
import http from '../api/http'

const loading = ref(false)
const overview = ref({})
const rows = ref([])
const exporting = ref(false)

const maxGap = computed(() => Math.max(1, ...rows.value.map((r) => r.total_gap || 0)))
const chartRows = computed(() =>
  [...rows.value]
    .filter((r) => (r.total_gap || 0) > 0)
    .sort((a, b) => (b.total_gap || 0) - (a.total_gap || 0))
    .slice(0, 10),
)
const chartMax = computed(() => Math.max(1, ...chartRows.value.map((r) => r.total_gap || 0)))

async function exportCsv() {
  exporting.value = true
  try {
    const token = localStorage.getItem('sjqu_token')
    const resp = await fetch('/api/v1/stats/credit-gap/export', {
      headers: { Authorization: `Bearer ${token}` },
    })
    if (!resp.ok) throw new Error(`导出失败 (${resp.status})`)
    const blob = await resp.blob()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = 'credit-gap.csv'
    a.click()
    URL.revokeObjectURL(url)
  } finally {
    exporting.value = false
  }
}

async function load() {
  loading.value = true
  try {
    const [o, g] = await Promise.all([
      http.get('/stats/overview'),
      http.get('/stats/credit-gap'),
    ])
    overview.value = o
    rows.value = g || []
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div v-loading="loading">
    <div class="toolbar">
      <div>
        <div class="panel-title">学分缺口统计</div>
        <div class="muted">按类别汇总全部学生的缺口人数与平均缺口，用于教学管理参考。</div>
      </div>
      <div>
        <el-button :icon="Refresh" @click="load">刷新</el-button>
        <el-button type="primary" plain :loading="exporting" @click="exportCsv">导出 CSV</el-button>
      </div>
    </div>

    <el-row :gutter="16" class="stat-row">
      <el-col :xs="12" :sm="8" :lg="4">
        <div class="stat-card"><div class="stat-label">学生</div><div class="stat-value">{{ overview.students ?? 0 }}</div></div>
      </el-col>
      <el-col :xs="12" :sm="8" :lg="4">
        <div class="stat-card"><div class="stat-label">培养方案</div><div class="stat-value">{{ overview.plans ?? 0 }}</div></div>
      </el-col>
      <el-col :xs="12" :sm="8" :lg="4">
        <div class="stat-card"><div class="stat-label">课程</div><div class="stat-value">{{ overview.courses ?? 0 }}</div></div>
      </el-col>
      <el-col :xs="12" :sm="8" :lg="4">
        <div class="stat-card"><div class="stat-label">类别</div><div class="stat-value">{{ overview.categories ?? 0 }}</div></div>
      </el-col>
      <el-col :xs="12" :sm="8" :lg="4">
        <div class="stat-card"><div class="stat-label">学期</div><div class="stat-value">{{ overview.semesters ?? 0 }}</div></div>
      </el-col>
    </el-row>

    <el-card shadow="never" class="panel-card">
      <template #header><div class="panel-title">类别缺口排行（Top 10）</div></template>
      <div v-if="chartRows.length" class="gap-chart">
        <div v-for="(r, idx) in chartRows" :key="`${r.plan_id}-${r.category_id}`" class="gap-chart-row">
          <div class="gap-chart-label" :title="`${r.plan_name} / ${r.category_name}`">
            <span class="gap-chart-rank">{{ idx + 1 }}</span>{{ r.category_name }}
          </div>
          <div class="gap-chart-track">
            <div class="gap-chart-bar" :style="{ width: Math.max(2, Math.round(((r.total_gap || 0) / chartMax) * 100)) + '%' }" />
          </div>
          <div class="gap-chart-value">{{ (r.total_gap || 0).toFixed(1) }}</div>
        </div>
      </div>
      <el-empty v-else description="暂无缺口数据" :image-size="70" />
    </el-card>

    <el-card shadow="never" class="panel-card">
      <template #header><div class="panel-title">类别缺口分布</div></template>
      <el-table :data="rows" stripe>
        <el-table-column prop="plan_name" label="培养方案" min-width="220" />
        <el-table-column prop="category_name" label="类别" min-width="180" />
        <el-table-column prop="required_credits" label="要求" width="90" />
        <el-table-column prop="student_count" label="学生数" width="90" />
        <el-table-column label="有缺口人数" width="110">
          <template #default="{ row }">
            <el-tag :type="row.gap_student_count > 0 ? 'danger' : 'success'" effect="light">{{ row.gap_student_count }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="total_gap" label="总缺口" width="100" />
        <el-table-column prop="average_gap" label="平均缺口" width="100" />
        <el-table-column label="缺口规模" min-width="180">
          <template #default="{ row }">
            <div class="gap-bar">
              <div class="gap-bar-inner" :style="{ width: Math.round(((row.total_gap || 0) / maxGap) * 100) + '%' }" />
            </div>
          </template>
        </el-table-column>
      </el-table>
      <el-empty v-if="!loading && rows.length === 0" description="暂无统计数据" />
    </el-card>
  </div>
</template>

<style scoped>
.gap-chart {
  padding: 4px 0;
}
.gap-chart-row {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 10px;
}
.gap-chart-label {
  width: 190px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 13px;
  color: #303133;
}
.gap-chart-rank {
  display: inline-block;
  width: 20px;
  height: 20px;
  margin-right: 6px;
  border-radius: 50%;
  background: #f0f2f5;
  color: #909399;
  font-size: 12px;
  line-height: 20px;
  text-align: center;
}
.gap-chart-track {
  flex: 1;
  height: 14px;
  border-radius: 7px;
  background: #f5f7fa;
  overflow: hidden;
}
.gap-chart-bar {
  height: 100%;
  border-radius: 7px;
  background: linear-gradient(90deg, #79bbff, #409eff);
  transition: width 0.3s ease;
}
.gap-chart-value {
  width: 64px;
  text-align: right;
  font-variant-numeric: tabular-nums;
  color: #606266;
}
</style>
