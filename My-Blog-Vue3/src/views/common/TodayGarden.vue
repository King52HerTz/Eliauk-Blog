<template>
  <section class="today-garden" aria-labelledby="today-garden-title">
    <div class="garden-copy">
      <div class="garden-heading">
        <div>
          <p class="garden-kicker">TODAY'S GARDEN</p>
          <h2 id="today-garden-title">今日庭院</h2>
        </div>
        <span class="garden-leaf" aria-hidden="true">
          <svg viewBox="0 0 64 64">
            <path d="M50 12C31 13 17 21 14 38c12 3 28-1 36-26Z" />
            <path d="M10 52c8-13 19-22 35-31" />
          </svg>
        </span>
      </div>

      <p class="garden-date">{{ displayDate }}</p>

      <dl class="garden-facts">
        <div>
          <dt><span class="fact-dot"></span>心情</dt>
          <dd>{{ status.mood }}</dd>
        </div>
        <div>
          <dt><span class="fact-sun"></span>天气</dt>
          <dd>{{ status.weather }}</dd>
        </div>
        <div class="wide">
          <dt><span class="fact-sprout"></span>正在做</dt>
          <dd>{{ status.doing }}</dd>
        </div>
        <div class="wide" v-if="status.music">
          <dt><span class="fact-note">♪</span>最近在听</dt>
          <dd>{{ status.music }}</dd>
        </div>
      </dl>

      <blockquote>“{{ status.quote }}”</blockquote>
      <p class="garden-update" v-if="displayUpdateTime">更新于 {{ displayUpdateTime }}</p>
    </div>

    <div class="garden-art" aria-hidden="true">
      <img :src="todayGardenArt" alt="" />
      <span class="petal petal-one"></span>
      <span class="petal petal-two"></span>
      <span class="petal petal-three"></span>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import api from "@/api";
import type { GardenStatus } from "@/types";
import todayGardenArt from "@/assets/theme/mahiru/v8/today-garden.webp";

const now = new Date();
const localDate = [
  now.getFullYear(),
  String(now.getMonth() + 1).padStart(2, "0"),
  String(now.getDate()).padStart(2, "0"),
].join("-");

const status = ref<GardenStatus>({
  statusDate: localDate,
  mood: "平静",
  weather: "夏日晴",
  doing: "整理博客，也在准备大三的暑假计划",
  music: "午后与风",
  quote: "慢一点也没关系，今天也在认真生活。",
  published: true,
});

const parseDate = (value: string): Date => {
  const plainDate = value?.slice(0, 10);
  const [year, month, day] = plainDate.split("-").map(Number);
  return year && month && day ? new Date(year, month - 1, day) : now;
};

const displayDate = computed(() =>
  new Intl.DateTimeFormat("zh-CN", {
    year: "numeric",
    month: "long",
    day: "numeric",
    weekday: "long",
  }).format(parseDate(status.value.statusDate))
);

const displayUpdateTime = computed(() => {
  if (!status.value.updateTime) return "";
  const date = new Date(status.value.updateTime);
  if (Number.isNaN(date.getTime())) return "";
  return new Intl.DateTimeFormat("zh-CN", {
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  }).format(date);
});

onMounted(async () => {
  try {
    const latest = await api.getTodayGardenStatus();
    if (latest) status.value = latest;
  } catch {
    // 接口未部署或暂时不可用时保留温和的默认状态。
  }
});
</script>

<style scoped lang="scss">
.today-garden {
  position: relative;
  display: grid;
  grid-template-columns: minmax(0, 1.04fr) minmax(280px, 0.96fr);
  box-sizing: border-box;
  width: min(100%, 1080px);
  min-height: 350px;
  margin: 22px auto 30px;
  overflow: hidden;
  color: #344c3e;
  background:
    radial-gradient(circle at 12% 15%, rgb(255 255 255 / 78%) 0 2px, transparent 3px),
    linear-gradient(135deg, #fffdf7 0%, #f8f6e9 54%, #edf4e8 100%);
  border: 1px solid rgb(120 151 123 / 56%);
  border-radius: 24px;
  box-shadow: 0 18px 44px rgb(64 92 70 / 13%);
  isolation: isolate;
}

.today-garden::before {
  content: "";
  position: absolute;
  inset: 10px;
  z-index: 2;
  pointer-events: none;
  border: 1px solid rgb(120 151 123 / 20%);
  border-radius: 18px;
}

.garden-copy {
  position: relative;
  z-index: 3;
  padding: 30px 22px 24px 36px;
}

.garden-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.garden-kicker {
  margin: 0 0 3px;
  color: #78977b;
  font: 600 11px/1.2 Georgia, serif;
  letter-spacing: 0.2em;
}

h2 {
  margin: 0;
  font-family: "STKaiti", "KaiTi", serif;
  font-size: clamp(28px, 2.6vw, 37px);
  font-weight: 600;
  letter-spacing: 0.08em;
}

.garden-leaf {
  width: 42px;
  height: 42px;
  margin-right: 8px;
  color: #78977b;
}

.garden-leaf svg {
  width: 100%;
  height: 100%;
  fill: none;
  stroke: currentcolor;
  stroke-linecap: round;
  stroke-linejoin: round;
  stroke-width: 2;
}

.garden-date {
  margin: 7px 0 16px;
  color: #728075;
  font-family: "STKaiti", "KaiTi", serif;
  font-size: 15px;
}

.garden-facts {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px 22px;
  margin: 0;
}

.garden-facts > div {
  display: flex;
  align-items: baseline;
  min-width: 0;
  padding-bottom: 7px;
  border-bottom: 1px dashed rgb(120 151 123 / 28%);
}

.garden-facts .wide {
  grid-column: 1 / -1;
  align-items: center;
  min-height: 40px;
  padding: 5px 12px;
  column-gap: 14px;
  border-bottom: 0;
  border-radius: 11px;
  background: linear-gradient(90deg, rgb(220 233 215 / 44%), rgb(255 253 247 / 28%));
}

.garden-facts .wide dt {
  min-width: 88px;
  align-self: stretch;
  border-right: 1px solid rgb(120 151 123 / 30%);
}

.garden-facts .wide dd {
  padding-left: 2px;
  line-height: 1.55;
}

dt {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  min-width: 74px;
  color: #78977b;
  font-size: 13px;
}

dd {
  min-width: 0;
  margin: 0;
  color: #3d5145;
  font-family: "STKaiti", "KaiTi", serif;
  font-size: 15px;
  line-height: 1.6;
}

.fact-dot,
.fact-sun,
.fact-sprout,
.fact-note {
  display: inline-grid;
  width: 18px;
  height: 18px;
  margin-right: 5px;
  place-items: center;
  color: #78977b;
}

.fact-dot {
  width: 9px;
  height: 9px;
  margin: 0 9px 0 1px;
  background: #e4b9ad;
  border: 2px solid #f9ebe7;
  border-radius: 50%;
}

.fact-sun {
  background: radial-gradient(circle, #e6c37b 0 3px, transparent 4px);
  border: 1px dotted #d5af5f;
  border-radius: 50%;
}

.fact-sprout::before {
  content: "⌇";
  color: #78977b;
  font-size: 22px;
  transform: rotate(24deg);
}

.fact-note {
  font: 18px/1 Georgia, serif;
}

blockquote {
  position: relative;
  margin: 16px 0 0;
  padding: 10px 16px;
  color: #465b4d;
  background: rgb(220 233 215 / 48%);
  border-left: 3px solid #91ac91;
  border-radius: 0 12px 12px 0;
  font-family: "STKaiti", "KaiTi", serif;
  font-size: 16px;
  line-height: 1.65;
}

.garden-update {
  margin: 10px 2px 0;
  color: #8c988e;
  font-size: 11px;
  text-align: right;
}

.garden-art {
  position: relative;
  min-height: 100%;
  overflow: hidden;
  background: #edf3e7;
}

.garden-art::after {
  content: "";
  position: absolute;
  inset: 0;
  background: linear-gradient(90deg, #faf8ec 0%, transparent 21%);
  pointer-events: none;
}

.garden-art img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  object-position: 66% center;
  filter: saturate(0.9) contrast(0.96);
}

.petal {
  position: absolute;
  z-index: 2;
  width: 9px;
  height: 15px;
  background: rgb(236 183 179 / 72%);
  border-radius: 80% 20% 70% 30%;
  box-shadow: 0 2px 6px rgb(95 71 69 / 12%);
}

.petal-one {
  top: 19%;
  right: 15%;
  transform: rotate(30deg);
}

.petal-two {
  right: 42%;
  bottom: 18%;
  transform: rotate(75deg) scale(0.72);
}

.petal-three {
  top: 44%;
  left: 20%;
  transform: rotate(-24deg) scale(0.62);
}

@media (max-width: 760px) {
  .today-garden {
    grid-template-columns: 1fr;
    min-height: 0;
  }

  .garden-art {
    grid-row: 1;
    min-height: 190px;
  }

  .garden-art::after {
    background: linear-gradient(0deg, #fffdf7 0%, transparent 24%);
  }

  .garden-copy {
    grid-row: 2;
    padding: 19px 20px 24px;
  }

  .garden-leaf {
    width: 38px;
    height: 38px;
  }
}

@media (max-width: 430px) {
  .garden-facts {
    grid-template-columns: 1fr;
  }

  .garden-facts .wide {
    grid-column: auto;
    column-gap: 10px;
    padding-inline: 9px;
  }

  .garden-facts .wide dt {
    min-width: 79px;
  }

  .garden-facts .wide dd {
    font-size: 14px;
  }
}
</style>
