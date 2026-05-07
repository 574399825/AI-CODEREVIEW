<template>
  <div class="dashboard">
    <!-- Stat cards -->
    <el-row :gutter="16" class="stat-row">
      <el-col :span="6" v-for="card in statCards" :key="card.label">
        <el-card shadow="never" class="stat-card" :style="{ borderTop: `3px solid ${card.color}` }">
          <div class="stat-inner">
            <div class="stat-info">
              <div class="stat-value">{{ card.value }}</div>
              <div class="stat-label">{{ card.label }}</div>
            </div>
            <el-icon :size="36" :color="card.color" class="stat-icon">
              <component :is="card.icon" />
            </el-icon>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- Charts row -->
    <el-row :gutter="16" class="chart-row">
      <!-- Trend chart -->
      <el-col :span="16">
        <el-card shadow="never" header="审查趋势（近30天）">
          <v-chart :option="trendOption" style="height: 280px" autoresize />
        </el-card>
      </el-col>

      <!-- Severity distribution -->
      <el-col :span="8">
        <el-card shadow="never" header="问题严重程度分布">
          <v-chart :option="severityOption" style="height: 280px" autoresize />
        </el-card>
      </el-col>
    </el-row>

    <!-- Member stats -->
    <el-card shadow="never" header="开发者提交分析（近30天）" class="member-card">
      <el-table :data="members" stripe size="small">
        <el-table-column prop="author" label="开发者" />
        <el-table-column prop="total" label="提交次数" sortable width="120" />
        <el-table-column prop="avg_score" label="平均评分" sortable width="120">
          <template #default="{ row }">
            <el-tag :type="scoreTagType(row.avg_score)" size="small">
              {{ row.avg_score?.toFixed(1) ?? '-' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="评分趋势" width="140">
          <template #default="{ row }">
            <el-progress
              :percentage="row.avg_score ?? 0"
              :color="scoreColor(row.avg_score)"
              :show-text="false"
              :stroke-width="6"
            />
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import VChart from 'vue-echarts'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart, PieChart } from 'echarts/charts'
import { GridComponent, TooltipComponent, LegendComponent } from 'echarts/components'
import { dashboardApi } from '@/api'
import type { DashboardOverview, TrendItem, MemberStat } from '@/types'

use([CanvasRenderer, LineChart, PieChart, GridComponent, TooltipComponent, LegendComponent])

const overview = ref<DashboardOverview | null>(null)
const trend = ref<TrendItem[]>([])
const members = ref<MemberStat[]>([])

const statCards = computed(() => [
  {
    label: '总审查次数',
    value: overview.value?.total ?? '-',
    icon: 'Document',
    color: '#409eff',
  },
  {
    label: '今日审查',
    value: overview.value?.today_total ?? '-',
    icon: 'DocumentChecked',
    color: '#67c23a',
  },
  {
    label: '平均评分',
    value: overview.value?.avg_score ? overview.value.avg_score.toFixed(1) : '-',
    icon: 'StarFilled',
    color: '#e6a23c',
  },
  {
    label: '项目数量',
    value: overview.value?.total_projects ?? '-',
    icon: 'FolderOpened',
    color: '#f56c6c',
  },
])

const trendOption = computed(() => ({
  tooltip: { trigger: 'axis' },
  grid: { left: 40, right: 20, top: 20, bottom: 30 },
  xAxis: {
    type: 'category',
    data: trend.value.map((t) => t.day),
    axisLabel: { fontSize: 11 },
  },
  yAxis: [
    { type: 'value', name: '次数', position: 'left', axisLabel: { fontSize: 11 } },
    { type: 'value', name: '评分', position: 'right', max: 100, axisLabel: { fontSize: 11 } },
  ],
  series: [
    {
      name: '审查次数',
      type: 'line',
      data: trend.value.map((t) => t.total),
      smooth: true,
      itemStyle: { color: '#409eff' },
      areaStyle: { color: 'rgba(64,158,255,0.1)' },
    },
    {
      name: '平均评分',
      type: 'line',
      yAxisIndex: 1,
      data: trend.value.map((t) => t.avg_score?.toFixed(1)),
      smooth: true,
      itemStyle: { color: '#67c23a' },
    },
  ],
}))

const severityColors: Record<string, string> = {
  critical: '#f56c6c',
  major: '#e6a23c',
  minor: '#409eff',
  info: '#909399',
}

const severityOption = computed(() => ({
  tooltip: { trigger: 'item', formatter: '{b}: {c} ({d}%)' },
  legend: { bottom: 0, textStyle: { fontSize: 11 } },
  series: [
    {
      type: 'pie',
      radius: ['40%', '70%'],
      center: ['50%', '45%'],
      data: (overview.value?.severity_distribution ?? []).map((s) => ({
        name: s.severity,
        value: s.count,
        itemStyle: { color: severityColors[s.severity] ?? '#909399' },
      })),
      label: { fontSize: 11 },
    },
  ],
}))

function scoreTagType(score: number): 'success' | 'warning' | 'danger' | 'info' {
  if (score >= 80) return 'success'
  if (score >= 60) return 'warning'
  if (score > 0) return 'danger'
  return 'info'
}

function scoreColor(score: number) {
  if (score >= 80) return '#67c23a'
  if (score >= 60) return '#e6a23c'
  return '#f56c6c'
}

onMounted(async () => {
  const [ov, tr, mb] = await Promise.allSettled([
    dashboardApi.overview(),
    dashboardApi.trend({ days: 30 }),
    dashboardApi.members({ days: 30 }),
  ])
  if (ov.status === 'fulfilled') overview.value = ov.value
  if (tr.status === 'fulfilled') trend.value = tr.value
  if (mb.status === 'fulfilled') members.value = mb.value
})
</script>

<style scoped>
.dashboard {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.stat-row {
  margin-bottom: 0;
}

.stat-card {
  border-radius: 8px;
}

.stat-inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.stat-value {
  font-size: 28px;
  font-weight: 700;
  color: #1a1d23;
  line-height: 1;
}

.stat-label {
  font-size: 13px;
  color: #909399;
  margin-top: 6px;
}

.stat-icon {
  opacity: 0.6;
}

.member-card {
  margin-top: 0;
}
</style>
