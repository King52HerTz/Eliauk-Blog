<template>
  <div class="dashboard">
    <header class="dashboard-head">
      <div><span>OVERVIEW</span><h1>站点访问概览</h1><p>看看这周有哪些访客循着春日的风来到这里。</p></div>
      <div class="head-mark">春日管理室</div>
    </header>

    <section class="summary-grid">
      <article><span>累计访问</span><strong>{{ totalSum }}</strong><small>全部历史记录</small></article>
      <article><span>今日访问</span><strong>{{ todaySum }}</strong><small>截至当前时间</small></article>
      <article><span>昨日访问</span><strong>{{ yesterdaySum }}</strong><small>完整自然日</small></article>
    </section>

    <section class="chart-panel panel">
      <div class="panel-title"><div><h2>近七日访问趋势</h2><p>每日访问记录变化</p></div><span>7 DAYS</span></div>
      <div ref="chartRef" class="weekly-chart"></div>
    </section>

    <section class="table-grid">
      <div class="panel table-panel">
        <div class="panel-title"><div><h2>访问地区 TOP 10</h2><p>累计访问地区分布</p></div></div>
        <el-table :data="historyInfo.province_all_top" stripe empty-text="暂无访问数据">
          <el-table-column type="index" label="#" width="52" />
          <el-table-column prop="province" label="省份" min-width="110" />
          <el-table-column prop="city" label="城市" min-width="100" />
          <el-table-column prop="count" label="访问" width="86" />
        </el-table>
      </div>
      <div class="panel table-panel">
        <div class="panel-title"><div><h2>活跃 IP TOP 10</h2><p>累计访问次数排行</p></div></div>
        <el-table :data="historyInfo.ip_all_top" stripe empty-text="暂无访问数据">
          <el-table-column type="index" label="#" width="52" />
          <el-table-column prop="ip" label="IP 地址" min-width="150" />
          <el-table-column prop="count" label="访问" width="86" />
        </el-table>
      </div>
    </section>

    <section class="panel today-panel">
      <div class="panel-title"><div><h2>今日访客</h2><p>已登录用户会显示头像与昵称</p></div><span>{{ historyInfo.today.users.length }} 位用户</span></div>
      <div v-if="historyInfo.today.users.length" class="visitor-list">
        <div v-for="user in historyInfo.today.users" :key="user.userId" class="visitor">
          <el-avatar :size="38" :src="user.avatar || webInfo.avatar" /><span>{{ user.userName }}</span>
        </div>
      </div>
      <div v-else class="empty-visitors">今天还没有已登录访客记录</div>
    </section>
  </div>
</template>

<script setup lang="ts">
import api from "@/api";
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from "vue";
import * as echarts from "echarts/core";
import { useStore } from "@/stores";
import type { IpStatisticsResponse } from "@/types";

const store = useStore();
const webInfo = computed(() => store.webInfo);
const chartRef = ref<HTMLElement | null>(null);
let chart: ReturnType<typeof echarts.init> | null = null;
const totalSum = ref(0);
const todaySum = ref(0);
const yesterdaySum = ref(0);
const weekly = ref<Array<{ date: string; count: number }>>([]);
const historyInfo = ref<IpStatisticsResponse["data"]>({
  province_all_top: [], ip_all_top: [],
  today: { ip: [], province: [], users: [] }, yesterday: { ip: [], province: [], users: [] },
});

const renderChart = () => {
  if (!chartRef.value) return;
  chart ||= echarts.init(chartRef.value);
  chart.setOption({
    animationDuration: 700,
    grid: { left: 38, right: 24, top: 28, bottom: 32 },
    tooltip: { trigger: "axis", backgroundColor: "rgba(255,253,247,.96)", borderColor: "#b8cdb4", textStyle: { color: "#405348" } },
    xAxis: { type: "category", boundaryGap: false, data: weekly.value.map((item) => item.date), axisLine: { lineStyle: { color: "#c7d6c3" } }, axisLabel: { color: "#78877b" } },
    yAxis: { type: "value", minInterval: 1, splitLine: { lineStyle: { color: "#e6ede3", type: "dashed" } }, axisLabel: { color: "#78877b" } },
    series: [{ type: "line", smooth: true, symbolSize: 8, data: weekly.value.map((item) => item.count), lineStyle: { width: 3, color: "#78977b" }, itemStyle: { color: "#c8898e", borderColor: "#fffdf7", borderWidth: 3 }, areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [{ offset: 0, color: "rgba(120,151,123,.34)" }, { offset: 1, color: "rgba(120,151,123,.02)" }]) } }],
  });
};

const getHistoryInfo = async () => {
  const res: IpStatisticsResponse = await api.getIpStatistics();
  historyInfo.value = res.data;
  totalSum.value = res.total_sum || 0;
  todaySum.value = res.today_sum || 0;
  yesterdaySum.value = res.yesterday_sum || 0;
  weekly.value = res.weekly || [];
  await nextTick(); renderChart();
};
const resizeChart = () => chart?.resize();
onMounted(() => { getHistoryInfo(); window.addEventListener("resize", resizeChart); });
onBeforeUnmount(() => { window.removeEventListener("resize", resizeChart); chart?.dispose(); });
</script>

<style scoped lang="scss">
.dashboard { padding: 26px; color: #405348; }
.dashboard-head { display: flex; align-items: center; justify-content: space-between; padding: 28px 32px; border: 1px solid #cbdac7; border-radius: 24px; background: radial-gradient(circle at 90% 0, rgb(232 184 195 / 28%), transparent 26%), linear-gradient(130deg, #fffdf7, #e9f1e4); box-shadow: 0 14px 38px rgb(65 99 75 / 9%); }
.dashboard-head span { color: #9b7b69; font-size: 10px; font-weight: 800; letter-spacing: .22em; }.dashboard-head h1 { margin: 5px 0 7px; font: 800 28px/1.2 "STKaiti", "KaiTi", serif; }.dashboard-head p { margin: 0; color: #77877a; }.head-mark { padding: 10px 17px; border: 1px solid #9cb29a; border-radius: 999px; color: #58715e; background: rgb(255 253 247 / 68%); }
.summary-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 18px; margin: 22px 0; }.summary-grid article { padding: 22px 25px; border: 1px solid #d4dfd1; border-radius: 20px; background: #fffdf8; box-shadow: 0 10px 28px rgb(65 99 75 / 7%); }.summary-grid span,.summary-grid small { display: block; color: #849087; }.summary-grid strong { display: block; margin: 6px 0; color: #55715d; font-size: 34px; }
.panel { border: 1px solid #d4dfd1; border-radius: 22px; background: #fffdf8; box-shadow: 0 12px 34px rgb(65 99 75 / 7%); }.chart-panel,.today-panel { padding: 24px 28px; }.panel-title { display: flex; align-items: center; justify-content: space-between; }.panel-title h2 { margin: 0 0 5px; font-size: 18px; }.panel-title p { margin: 0; color: #89948c; font-size: 12px; }.panel-title > span { padding: 6px 11px; border-radius: 999px; color: #68816d; background: #edf3e9; font-size: 11px; font-weight: 800; }.weekly-chart { height: 310px; }
.table-grid { display: grid; grid-template-columns: repeat(2, minmax(0,1fr)); gap: 20px; margin: 22px 0; }.table-panel { overflow: hidden; }.table-panel .panel-title { padding: 22px 24px 15px; }.table-panel :deep(.el-table) { --el-table-header-bg-color: #edf3e9; --el-table-row-hover-bg-color: #f3f7f0; }
.visitor-list { display: flex; flex-wrap: wrap; gap: 12px; margin-top: 20px; }.visitor { display: flex; align-items: center; gap: 9px; padding: 7px 12px 7px 7px; border: 1px solid #d7e2d4; border-radius: 999px; background: #f5f8f1; }.empty-visitors { padding: 34px; color: #98a29a; text-align: center; }
@media (max-width: 900px) { .table-grid { grid-template-columns: 1fr; }.dashboard { padding: 16px; } }
@media (max-width: 620px) { .summary-grid { grid-template-columns: 1fr; }.head-mark { display: none; }.dashboard-head { padding: 22px; } }
</style>
