<script setup>
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Refresh, Opportunity, ChatDotRound } from '@element-plus/icons-vue'
import http from '../api/http'

const router = useRouter()
const loading = ref(false)
const semesters = ref([])
const semester = ref('')
const interests = ref('')
const preferEasy = ref(false)
const preferNature = ref(0)
const rows = ref([])

function buildParams() {
  const params = {}
  if (semester.value) params.semester = semester.value
  if (interests.value.trim()) params.interests = interests.value.trim()
  if (preferEasy.value) params.prefer_easy = true
  if (preferNature.value) params.prefer_nature = preferNature.value
  return params
}

function natureLabel(nature) {
  return nature === 1 ? '必修' : nature === 2 ? '选修' : '未分类'
}

async function loadSemesters() {
  const data = await http.get('/semesters', { params: { page: 1, size: 100 } })
  semesters.value = data.list || []
}

async function load() {
  loading.value = true
  try {
    rows.value = await http.get('/recommendations', { params: buildParams() })
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  await loadSemesters()
  await load()
})
</script>

<template>
  <div>
    <div class="recommend-banner">
      <div>
        <div class="hero-kicker">COURSE RECOMMENDATION</div>
        <h2>选课推荐</h2>
        <p>基于学分缺口、已修课程、先修关系和开课学期筛选。只推荐当前课程库中真实存在且已排课的课程。</p>
      </div>
      <el-icon :size="44"><Opportunity /></el-icon>
    </div>

    <div class="toolbar">
      <div class="toolbar-left">
        <el-select v-model="semester" clearable placeholder="全部学期" style="width: 240px" @change="load">
          <el-option v-for="s in semesters" :key="s.code" :label="`${s.code} · ${s.display_name}`" :value="s.code" />
        </el-select>
        <el-input v-model="interests" clearable placeholder="兴趣关键词，如 编程,数学" style="width: 220px" @keyup.enter="load" />
        <el-select v-model="preferNature" style="width: 130px" @change="load">
          <el-option label="性质不限" :value="0" />
          <el-option label="偏好必修" :value="1" />
          <el-option label="偏好选修" :value="2" />
        </el-select>
        <el-checkbox v-model="preferEasy" @change="load">偏好轻负担</el-checkbox>
        <el-button :icon="Refresh" @click="load">刷新推荐</el-button>
        <el-button type="primary" plain :icon="ChatDotRound" @click="router.push('/my/chat')">让 AI 帮我规划</el-button>
      </div>
      <span class="muted">共 {{ rows.length }} 门候选课程</span>
    </div>

    <el-card shadow="never" class="panel-card">
      <el-table v-loading="loading" :data="rows" stripe>
        <el-table-column label="课程" min-width="240">
          <template #default="{ row }">
            <div class="course-name">{{ row.course_name }}</div>
            <div class="muted">{{ row.course_code }} · {{ natureLabel(row.nature) }}</div>
          </template>
        </el-table-column>
        <el-table-column prop="credits" label="学分" width="90" />
        <el-table-column prop="category_name" label="补足类别" min-width="160" />
        <el-table-column label="开课学期" min-width="200">
          <template #default="{ row }">
            <el-tag v-for="s in row.semesters" :key="s" class="semester-tag" effect="plain">{{ s }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="reason" label="推荐理由" min-width="200" />
        <el-table-column label="偏好匹配" min-width="180">
          <template #default="{ row }">
            <div v-if="row.preference_reason">
              <el-tag size="small" type="success" effect="plain">+{{ row.preference_score }}</el-tag>
              <span class="muted pref-reason">{{ row.preference_reason }}</span>
            </div>
            <span v-else class="muted">-</span>
          </template>
        </el-table-column>
      </el-table>
      <el-empty v-if="!loading && rows.length === 0" description="当前没有满足条件的推荐课程" />
    </el-card>
  </div>
</template>

<style scoped>
.toolbar-left {
  flex-wrap: wrap;
}
.pref-reason {
  margin-left: 6px;
  font-size: 12px;
}
</style>
