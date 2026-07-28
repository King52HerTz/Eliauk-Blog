<template>
  <aside
    class="mahiru-waifu"
    :class="{ collapsed, 'wheel-open': wheelOpen, 'is-closing': closing, 'is-recalling': recalling }"
    aria-label="椎名真昼看板娘"
  >
    <button
      v-if="collapsed"
      type="button"
      class="waifu-reopen"
      title="唤回真昼"
      aria-label="唤回真昼"
      @click="recallWaifu"
    >
      <span class="control-aura" aria-hidden="true"></span>
      <img :src="recallIcon" alt="" />
    </button>

    <template v-else>
      <Transition name="bubble">
        <div v-if="showBubble" class="waifu-bubble" role="status">{{ message }}</div>
      </Transition>

      <nav class="waifu-wheel" aria-label="真昼快捷轮盘">
        <button
          v-for="tool in tools"
          :key="tool.action"
          type="button"
          class="wheel-tool"
          :class="`wheel-tool-${tool.action}`"
          :title="tool.label"
          @click.stop="runTool(tool.action, tool.message)"
        >
          <img :src="tool.icon" alt="" />
          <span>{{ tool.label }}</span>
        </button>
      </nav>

      <button
        type="button"
        class="waifu-close"
        title="暂时收起真昼"
        aria-label="暂时收起真昼"
        @click.stop="closeWaifu"
      >
        <span class="control-aura" aria-hidden="true"></span>
        <img :src="closeIcon" alt="" />
      </button>

      <button
        type="button"
        class="waifu-character"
        title="点击真昼展开快捷轮盘"
        :aria-expanded="wheelOpen"
        @click="toggleWheel"
      >
        <span class="petal petal-one" aria-hidden="true"></span>
        <span class="petal petal-two" aria-hidden="true"></span>
        <img :key="currentPose" :src="poseImage" alt="椎名真昼风格看板娘" />
      </button>

      <div class="waifu-name">
        <span>椎名真昼</span>
        <small>{{ wheelOpen ? "快捷轮盘已展开" : "春日值班中" }}</small>
      </div>
    </template>
  </aside>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { useStore } from "@/stores";
import idleImage from "@/assets/theme/mahiru/v6/waifu-idle.png";
import waveImage from "@/assets/theme/mahiru/v6/waifu-wave.png";
import pointImage from "@/assets/theme/mahiru/v6/waifu-point.png";
import farewellImage from "@/assets/theme/mahiru/v6/waifu-farewell.png";
import happyImage from "@/assets/theme/mahiru/v7/waifu-happy.png";
import annoyedImage from "@/assets/theme/mahiru/v7/waifu-annoyed.png";
import sadImage from "@/assets/theme/mahiru/v7/waifu-sad.png";
import surprisedImage from "@/assets/theme/mahiru/v7/waifu-surprised.png";
import recallIcon from "@/assets/theme/mahiru/v6/waifu-recall.png";
import closeIcon from "@/assets/theme/mahiru/v6/waifu-close.png";
import randomIcon from "@/assets/theme/mahiru/v2/tool-random.png";
import backgroundIcon from "@/assets/theme/mahiru/v2/tool-background.png";
import sakuraIcon from "@/assets/theme/mahiru/v2/tool-sakura.png";
import adminIcon from "@/assets/theme/mahiru/v2/tool-admin.png";

type Pose = "idle" | "wave" | "point" | "farewell" | "happy" | "annoyed" | "sad" | "surprised";
type ToolAction = "random" | "background" | "sakura" | "admin";

const router = useRouter();
const store = useStore();
const collapsed = ref(false);
const closing = ref(false);
const recalling = ref(false);
const wheelOpen = ref(false);
const showBubble = ref(true);
const message = ref("");
const currentPose = ref<Pose>("idle");
let hideTimer: number | undefined;
let poseTimer: number | undefined;
let greetingTimer: number | undefined;

const poseMap: Record<Pose, string> = {
  idle: idleImage,
  wave: waveImage,
  point: pointImage,
  farewell: farewellImage,
  happy: happyImage,
  annoyed: annoyedImage,
  sad: sadImage,
  surprised: surprisedImage,
};

const emotionPoses: Pose[] = ["happy", "annoyed", "sad", "surprised", "wave"];

const poseImage = computed(() => poseMap[currentPose.value]);
const tools: Array<{ action: ToolAction; label: string; message: string; icon: string }> = [
  { action: "random", label: "随机文章", message: "让我替你挑一篇文章吧。", icon: randomIcon },
  { action: "background", label: "更换背景", message: "换一种风景，也换一种心情。", icon: backgroundIcon },
  { action: "sakura", label: "樱花特效", message: "樱花的开关交给你啦。", icon: sakuraIcon },
  { action: "admin", label: "后台管理", message: "正在为你打开管理后台。", icon: adminIcon },
];

const greetings = [
  "欢迎回来。要先喝杯茶，再慢慢看看吗？",
  "点击我，就能打开四个常用功能的快捷轮盘。",
  "今天也请好好照顾自己，不要一直盯着屏幕哦。",
  "樱花正在悄悄落下来，你发现了吗？",
];

const timeGreeting = () => {
  const hour = new Date().getHours();
  if (hour < 6) return "已经很晚了。看完这一页就去休息，好吗？";
  if (hour < 11) return "早上好。愿今天从一杯温热的茶开始。";
  if (hour < 14) return "午安。忙碌的时候，也别忘记按时吃饭。";
  if (hour < 18) return "下午好。阳光正合适，慢慢逛一会儿吧。";
  return "晚上好。今天也辛苦了，欢迎回到这里。";
};

const setPoseTemporarily = (pose: Pose, duration = 1400) => {
  window.clearTimeout(poseTimer);
  currentPose.value = pose;
  poseTimer = window.setTimeout(() => {
    if (!closing.value && !collapsed.value) currentPose.value = "idle";
  }, duration);
};

const speak = (custom?: string) => {
  window.clearTimeout(hideTimer);
  message.value = custom || greetings[Math.floor(Math.random() * greetings.length)];
  showBubble.value = true;
  hideTimer = window.setTimeout(() => { showBubble.value = false; }, 6500);
};

const toggleWheel = () => {
  wheelOpen.value = !wheelOpen.value;
  setPoseTemporarily(wheelOpen.value ? "point" : "wave");
  speak(wheelOpen.value ? "常用功能都放在这里了，选一个吧。" : "轮盘已经收好，需要时再叫我。" );
};

const runTool = async (action: ToolAction, toolMessage: string) => {
  const actionPose: Record<ToolAction, Pose> = {
    random: "surprised",
    background: "happy",
    sakura: "happy",
    admin: "wave",
  };
  setPoseTemporarily(actionPose[action], 1800);
  speak(toolMessage);
  if (action === "admin") {
    await router.push(store.currentAdmin?.accessToken ? "/backendMain" : "/verifyLogin");
    return;
  }
  window.dispatchEvent(new CustomEvent("mahiru-tool", { detail: { action } }));
};

const closeWaifu = () => {
  if (closing.value) return;
  wheelOpen.value = false;
  closing.value = true;
  currentPose.value = "farewell";
  speak("那我先在一旁等你，需要时再唤我回来吧。" );
  window.setTimeout(() => {
    collapsed.value = true;
    closing.value = false;
    showBubble.value = false;
  }, 820);
};

const recallWaifu = () => {
  recalling.value = true;
  collapsed.value = false;
  currentPose.value = "wave";
  speak("我回来啦。很高兴又见到你。" );
  window.setTimeout(() => {
    recalling.value = false;
    setPoseTemporarily("idle", 100);
  }, 1100);
};

onMounted(() => {
  speak(timeGreeting());
  greetingTimer = window.setInterval(() => {
    setPoseTemporarily(emotionPoses[Math.floor(Math.random() * emotionPoses.length)], 2600);
    speak();
  }, 45000);
});

onBeforeUnmount(() => {
  window.clearTimeout(hideTimer);
  window.clearTimeout(poseTimer);
  window.clearInterval(greetingTimer);
});
</script>

<style scoped lang="scss">
.mahiru-waifu {
  position: fixed;
  left: 12px;
  bottom: 10px;
  z-index: 120;
  width: 390px;
  height: 390px;
  pointer-events: none;
  filter: drop-shadow(0 16px 18px rgb(58 73 60 / 16%));
}

.waifu-character {
  position: absolute;
  left: 0;
  bottom: 20px;
  width: 210px;
  height: 318px;
  padding: 0;
  border: 0;
  background: transparent;
  cursor: pointer;
  pointer-events: auto;
}

.waifu-character img {
  width: 100%;
  height: 100%;
  object-fit: contain;
  object-position: center bottom;
  transform-origin: 50% 100%;
  animation: waifu-breathe 4.6s ease-in-out infinite;
}

.waifu-character:hover img { transform: translateY(-5px) scale(1.02); }

.waifu-bubble {
  position: absolute;
  left: 138px;
  bottom: 318px;
  width: 220px;
  padding: 13px 16px;
  border: 1px solid rgb(120 151 123 / 44%);
  border-radius: 18px 18px 18px 5px;
  color: #405348;
  background: rgb(255 253 247 / 95%);
  box-shadow: 0 12px 30px rgb(65 99 75 / 14%);
  backdrop-filter: blur(12px);
  font: 14px/1.65 "STKaiti", "KaiTi", serif;
  pointer-events: auto;
}

.waifu-bubble::after {
  content: "";
  position: absolute;
  left: 17px;
  bottom: -7px;
  width: 13px;
  height: 13px;
  border-right: 1px solid rgb(120 151 123 / 34%);
  border-bottom: 1px solid rgb(120 151 123 / 34%);
  background: #fffdf7;
  transform: rotate(45deg);
}

.waifu-wheel {
  position: absolute;
  left: 118px;
  bottom: 88px;
  width: 230px;
  height: 230px;
  pointer-events: none;
}

.waifu-wheel::before {
  content: "";
  position: absolute;
  inset: 37px;
  border: 1px dashed rgb(120 151 123 / 52%);
  border-radius: 50%;
  opacity: 0;
  transform: scale(.65) rotate(-35deg);
  transition: opacity .3s ease, transform .55s cubic-bezier(.2,.9,.2,1);
}

.wheel-open .waifu-wheel::before { opacity: 1; transform: scale(1) rotate(0); }

.wheel-tool {
  position: absolute;
  display: grid;
  grid-template-columns: 46px auto;
  align-items: center;
  gap: 7px;
  min-width: 46px;
  height: 46px;
  padding: 0;
  overflow: hidden;
  border: 1px solid rgb(120 151 123 / 45%);
  border-radius: 999px;
  color: #46604d;
  background: rgb(255 253 247 / 96%);
  box-shadow: 0 9px 24px rgb(65 99 75 / 14%);
  opacity: 0;
  transform: translate(-54px, 70px) scale(.35) rotate(-35deg);
  transition: opacity .25s ease, transform .5s cubic-bezier(.2,.9,.2,1), min-width .22s ease, padding .22s ease;
  pointer-events: none;
  cursor: pointer;
}

.wheel-tool img { width: 39px; height: 39px; margin-left: 3px; object-fit: contain; }
.wheel-tool span { padding-right: 12px; white-space: nowrap; font-size: 12px; font-weight: 800; }
.wheel-tool:hover { min-width: 126px; padding-right: 4px; filter: brightness(1.04); }
.wheel-tool-random { left: 68px; top: 0; }
.wheel-tool-background { right: 0; top: 57px; }
.wheel-tool-sakura { right: 9px; bottom: 52px; }
.wheel-tool-admin { left: 61px; bottom: 0; }

.wheel-open .wheel-tool { opacity: 1; transform: translate(0, 0) scale(1) rotate(0); pointer-events: auto; }
.wheel-open .wheel-tool:nth-child(2) { transition-delay: .06s; }
.wheel-open .wheel-tool:nth-child(3) { transition-delay: .12s; }
.wheel-open .wheel-tool:nth-child(4) { transition-delay: .18s; }

.waifu-close,
.waifu-reopen {
  position: absolute;
  display: grid;
  place-items: center;
  padding: 0;
  border: 0;
  border-radius: 50%;
  background: transparent;
  cursor: pointer;
  pointer-events: auto;
}

.waifu-close { z-index: 4; left: 6px; bottom: 322px; width: 52px; height: 52px; }
.waifu-reopen { left: 0; bottom: 0; width: 72px; height: 72px; }
.waifu-close img, .waifu-reopen img { position: relative; z-index: 2; width: 100%; height: 100%; object-fit: contain; }
.waifu-reopen img { animation: recall-float 2.8s ease-in-out infinite; }
.control-aura { position: absolute; inset: -5px; border: 1px solid rgb(143 170 139 / 65%); border-radius: 50%; animation: aura-pulse 2s ease-out infinite; }
.waifu-close:hover img, .waifu-reopen:hover img { transform: scale(1.08) rotate(4deg); filter: drop-shadow(0 0 12px rgb(218 169 177 / 65%)); }

.waifu-name {
  position: absolute;
  left: 25px;
  bottom: 0;
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 5px 10px;
  border: 1px solid rgb(120 151 123 / 32%);
  border-radius: 999px;
  color: #506657;
  background: rgb(255 253 247 / 91%);
  box-shadow: 0 7px 20px rgb(65 99 75 / 10%);
}
.waifu-name span { font: 700 13px/1 "STKaiti", "KaiTi", serif; }
.waifu-name small { color: #89998d; font-size: 9px; }

.mahiru-waifu.collapsed { width: 82px; height: 82px; }
.is-closing .waifu-character { animation: waifu-close-exit .85s ease both; }
.is-closing::after, .is-recalling::after { content: ""; position: absolute; left: 36px; bottom: 42px; width: 155px; height: 155px; border: 2px solid rgb(218 169 177 / 72%); border-radius: 50%; animation: magic-ring .9s ease-out both; }
.is-recalling .waifu-character { animation: waifu-recall-enter 1.05s cubic-bezier(.2,.9,.2,1) both; }

.petal { position: absolute; z-index: 2; width: 10px; height: 7px; border-radius: 90% 10% 80% 20%; background: linear-gradient(135deg,#f7d8db,#d9959c); opacity:.8; }
.petal-one { left: 34px; top: 44px; animation: petal-drift 4s ease-in-out infinite; }
.petal-two { right: 28px; top: 116px; animation: petal-drift 4.8s 1s ease-in-out infinite reverse; }
.bubble-enter-active,.bubble-leave-active { transition: opacity .25s ease, transform .25s ease; }
.bubble-enter-from,.bubble-leave-to { opacity:0; transform:translateY(8px) scale(.96); }

@keyframes waifu-breathe { 0%,100%{transform:translateY(0) rotate(-.25deg)} 50%{transform:translateY(-5px) rotate(.35deg)} }
@keyframes petal-drift { 0%,100%{transform:translate(0,0) rotate(0)} 50%{transform:translate(10px,13px) rotate(145deg)} }
@keyframes aura-pulse { 0%{opacity:.8;transform:scale(.88)} 70%,100%{opacity:0;transform:scale(1.28)} }
@keyframes recall-float { 0%,100%{transform:translateY(0)} 50%{transform:translateY(-7px)} }
@keyframes magic-ring { 0%{opacity:.85;transform:scale(.35) rotate(0)} 100%{opacity:0;transform:scale(1.55) rotate(80deg)} }
@keyframes waifu-close-exit { to{opacity:0;transform:translate(-25px,28px) scale(.72) rotate(-7deg);filter:blur(3px)} }
@keyframes waifu-recall-enter { from{opacity:0;transform:translate(-30px,42px) scale(.65);filter:blur(4px)} to{opacity:1;transform:none;filter:none} }

@media (prefers-reduced-motion: reduce) {
  .waifu-character img,.petal,.waifu-reopen img,.control-aura { animation:none; }
}
@media (max-width: 760px) { .mahiru-waifu { display:none; } }
</style>
