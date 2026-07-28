<template>
  <div id="app" @contextmenu.prevent="openMenu($event)">
    <router-view />
    <!-- 页脚 -->
    <div
      class="sf-my__footer"
      v-if="!['/user', '/love', '/verifyLogin'].includes($route.path) && !$route.meta.requiresAuth"
    >
      <myFooter />
    </div>
    <MahiruWaifu v-if="!$route.meta.requiresAuth && !['/verifyLogin', '/backend'].includes($route.path)" />
    <transition name="loading-fade">
      <div v-if="$store.isShowLoading" class="loading myCenter">
        <div class="loading-veil"></div>
        <div class="loading-card">
          <span class="loading-kicker">MAHIRU'S GARDEN</span>
          <h2>正在为你翻开下一页</h2>
          <div class="loading-line" aria-hidden="true">
            <i></i>
          </div>
          <p>稍等片刻，真昼正在整理沿途的花与光。</p>
        </div>
      </div>
    </transition>
    <!-- 右键菜单部分 -->
    <ul v-show="visible" :style="{ left: left + 'px', top: top + 'px' }" class="contextmenu">
      <div class="rightMenu-group">
        <div class="rightMenu-item">
          <i class="fa fa-arrow-left" @click="backAndForward('2')"></i>
        </div>
        <div class="rightMenu-item">
          <i class="fa fa-arrow-right" @click="backAndForward('1')"></i>
        </div>
        <div class="rightMenu-item">
          <i class="fa fa-repeat" @click="refresh"></i>
        </div>
      </div>
      <div class="rightMenu-group rightMenu-line">
        <p @click="router.push('/')" class="rightMenu-item">
          <i class="fa fa-home"></i>
          <span>博客首页</span>
        </p>
        <p @click="dayAndNight" class="rightMenu-item">
          <i class="fa fa-adjust"></i>
          <span>昼夜切换</span>
        </p>
        <p @click="onCopy" class="rightMenu-item">
          <i class="fa fa-code-fork"></i>
          <span>加入我们</span>
        </p>
        <p @click="changeTheme" class="rightMenu-item">
          <i class="fa fa-image"></i>
          <span>美化设置</span>
        </p>
        <p @click="router.push('/tags?labelId=15')" class="rightMenu-item">
          <i class="fa fa-bookmark"></i>
          <span>标签</span>
        </p>
        <p @click="router.push('/sort?sortId=1')" class="rightMenu-item">
          <i class="fa fa-folder-open"></i>
          <span>分类</span>
        </p>
      </div>
    </ul>
  </div>
</template>
<script setup lang="ts">
import {
  ref,
  watch,
  onMounted,
  onBeforeUnmount,
  nextTick,
  defineAsyncComponent,
  computed,
} from "vue";
import { useRouter } from "vue-router";
import { useGlobalProperties } from "@/composables/useGlobalProperties";
import { notifySuccess } from "@/utils/notify";
import constant from "@/utils/constant";
import api from "@/api";

const myFooter = defineAsyncComponent(() => import("./views/common/footer.vue"));
const MahiruWaifu = defineAsyncComponent(() => import("./views/common/MahiruWaifu.vue"));

const { $store, $route, $common } = useGlobalProperties();
const router = useRouter();

// 获取用户和位置信息
const currentUser = computed(() => $store.currentUser);
const currentAdmin = computed(() => $store.currentAdmin);
const locationInfo = computed(() => $store.locationInfo);


// IP 记录逻辑（会话级防重复，用户ID由服务端从Token自动识别）
const SESSION_KEY = "ip_recorded";

const submitIPRecord = async (): Promise<void> => {
  if (!locationInfo.value.isLoaded) return;
  if (!locationInfo.value.city && !locationInfo.value.province) return;

  // 获取当前用户标识，用于区分是否需要重新提交
  const userId: number = currentUser.value?.id ?? currentAdmin.value?.id ?? 0;
  const recordKey = String(userId);

  // 如果已以当前身份提交过，不重复提交
  if (sessionStorage.getItem(SESSION_KEY) === recordKey) return;

  try {
    await api.submitLocation({
      province: locationInfo.value.province,
      city: locationInfo.value.city,
    });
    sessionStorage.setItem(SESSION_KEY, recordKey);
  } catch {
    /* ignored */
  }
};

// 监听位置信息加载完成
watch(
  () => locationInfo.value.isLoaded,
  (isLoaded) => {
    if (isLoaded) {
      submitIPRecord();
    }
  },
  { immediate: true }
);

// 监听用户/管理员登录状态变化（登录后重新提交，服务端自动关联用户）
watch(
  () => currentUser.value?.id ?? currentAdmin.value?.id,
  (newId) => {
    if (newId && locationInfo.value.isLoaded) {
      submitIPRecord();
    }
  },
  { immediate: true }
);

const scrollProgress = ref<number>(0);
const visible = ref<boolean>(false); // 是否展示右键菜单
const top = ref<number>(0);
const left = ref<number>(0);
const copyContent = ref<string>(constant.wechatId);

// 初始化主题
if (window.CSS && window.CSS.registerProperty) {
  window.CSS.registerProperty({
    name: "--p1",
    syntax: "<percentage>",
    inherits: false,
    initialValue: "0%",
  });
}

// 黑夜
if (localStorage.getItem("theme") == "false") {
  document.documentElement.dataset.theme = localStorage.getItem("themeColor")
    ? "theme2-dark"
    : "dark";
  if (document.documentElement.dataset.theme === "theme2-dark") {
    const root = document.querySelector(":root") as HTMLElement | null;
    if (root) {
      root.style.setProperty("--themeColor", localStorage.getItem("themeColor"));
      $common.getThemeRgb();
    }
  }
} else {
  if (localStorage.getItem("themeColor")) {
    const root = document.querySelector(":root") as HTMLElement | null;
    if (root) {
      root.style.setProperty("--themeColor", localStorage.getItem("themeColor"));
      $common.getThemeRgb();
    }
    document.documentElement.dataset.theme = "theme2";
  } else {
    document.documentElement.dataset.theme = "light";
  }
}

watch(
  () => $store.isShowLoading,
  (value) => {
    if (value) {
      document.body.style.overflow = "hidden";
    } else {
      document.body.style.overflow = "auto";
    }
  }
);

// 监听 visible，来触发关闭右键菜单，调用关闭菜单的方法
watch(visible, (value) => {
  if (value) {
    document.body.addEventListener("click", closeMenu);
  } else {
    document.body.removeEventListener("click", closeMenu);
  }
});

onMounted(() => {
  window.addEventListener("scroll", handleScroll, { passive: true }); // 监听滚动条事件
  window.addEventListener("beforeunload", handleBeforeUnload);
  const consoleTitleStyle = `
font: 700 22px/1.6 "Microsoft YaHei", sans-serif;
color: #6f9274;
text-shadow: 0 1px 0 #fff, 0 0 8px rgba(213, 143, 154, .24);
`;
  const consoleQuoteStyle = `
font: 14px/1.9 "Yu Mincho", "Hiragino Mincho ProN", serif;
color: #738c78;
`;
  const consoleQuote = `
ようこそ、Eliaukの小さな庭へ。
ここには、コードと日々の暮らし、
そして、ふと浮かんだ小さな想いを綴っています。
せっかくここまで来てくださったのですから、どうぞごゆっくり。

「つべこべ言わずに甘えてください」
     —— 椎名真昼
     『お隣の天使様にいつの間にか駄目人間にされていた件』`;
  console.log(
    `%c🌸 Eliauk × 椎名真昼
%c${consoleQuote}`,
    consoleTitleStyle,
    consoleQuoteStyle
  );
  nextTick(() => {
    // 禁止右键
    document.oncontextmenu = (): boolean => false;
  });
});

onBeforeUnmount(() => {
  window.removeEventListener("beforeunload", handleBeforeUnload);
  window.removeEventListener("scroll", handleScroll);
});

// 打开右键菜单
const openMenu = (e: MouseEvent): void => {
  visible.value = true;
  top.value = e.pageY;
  left.value = e.pageX;
};

// 关闭右键菜单
const closeMenu = (): void => {
  visible.value = false;
};

// 路由跳转
const backAndForward = (val: string): void => {
  if (val === "1") {
    window.history.forward();
  } else {
    window.history.back();
  }
};

// 刷新
const refresh = (): void => {
  location.reload();
};

// 昼夜切换
const dayAndNight = (): void => {
  const changeColorRef = document.getElementById("changeColorRef");
  const switchBtnRef = document.getElementById("switchBtnRef") as HTMLInputElement | null;
  if (changeColorRef) {
    changeColorRef.click();
  }
  if (switchBtnRef) {
    switchBtnRef.checked = !switchBtnRef.checked;
  }
};

// 加入我们（使用现代 Clipboard API，兼容旧浏览器）
const onCopy = async (): Promise<void> => {
  try {
    await navigator.clipboard.writeText(copyContent.value);
  } catch {
    const input = document.createElement("input");
    input.value = copyContent.value;
    document.body.appendChild(input);
    input.select();
    document.execCommand("Copy");
    document.body.removeChild(input);
  }
  notifySuccess("本博主的微信已经到你的剪贴板啦，快加入我们吧~~🎉");
};

// 美化设置
const changeTheme = (): void => {
  const changeThemeRef = document.getElementById("changeThemeRef");
  if (changeThemeRef) {
    changeThemeRef.click();
  }
};

const handleScroll = (): void => {
  // 屏幕剩余的高度
  const surplus = document.documentElement.scrollHeight - document.documentElement.clientHeight;
  // 当前滑动高度
  let scrollY = document.documentElement.scrollTop;
  if (scrollY < 0) {
    scrollY = 0;
  }
  if (scrollY > 0) {
    visible.value = false;
  }
  // 当前位置百分比小数
  scrollProgress.value = scrollY / surplus;
  $store.setTopPercentage(Math.floor(scrollProgress.value * 100));
  // 设置导航栏，这里使用NProgress.set() 动态更改进度条
  if (window.NProgress) {
    window.NProgress.set(scrollProgress.value);
  }
};

const handleBeforeUnload = (): void => {
  $store.setTopPercentage(0);
};
</script>
<style lang="scss">
#nprogress {
  .bar {
    background: linear-gradient(to right, var(--green1), var(--red)) no-repeat !important;
    height: 5px !important;
  }
  .peg {
    box-shadow: 0 0 10px var(--transparent), 0 0 5px var(--transparent) !important;
  }
}

</style>
<style lang="scss" scoped>
#app {
  .contextmenu {
    margin: 0;
    background: var(--white);
    z-index: 3000;
    position: absolute;
    width: 9rem;
    height: fit-content;
    border-radius: 12px;
    border: 1px solid var(--favoriteBg);
    font-size: 12px;
    font-weight: 700;
    color: var(--black5);
    transition: 0.3s ease;
    padding: 0 0.25rem;

    .rightMenu-group {
      padding: 0.35rem 0.3rem;
      display: flex;
      justify-content: space-between;

      &:not(:nth-last-child(1)) {
        border-bottom: 1px dashed var(--miniMask);
      }

      &.rightMenu-line {
        display: block;

        .rightMenu-item {
          margin: 0.25rem 0;
          padding: 0.25rem 0;
          display: flex;
          font-size: 15px;

          i {
            margin: 0 0.25rem;
          }

          span {
            line-height: 1.5rem;
            font-weight: 500;
          }
        }
      }

      .rightMenu-item {
        border-radius: 8px;
        transition: 0.3s ease;

        i {
          font-size: 15px;
          display: inline-block;
          text-align: center;
          line-height: 1.5rem;
          font-weight: 900;
          width: 1.5rem;
          padding: 0 0.25rem;
        }

        &:hover {
          background-color: var(--blue25);
          color: var(--white);
          box-shadow: 0 8px 12px -3px var(--miniMask);
        }
      }
    }
  }

  .loading {
    width: 100vw;
    height: 100vh;
    isolation: isolate;
    overflow: hidden;
    background:
      linear-gradient(90deg, rgb(249 247 235 / 94%) 0%, rgb(249 247 235 / 66%) 42%, rgb(49 75 59 / 10%) 100%),
      url("/loading-mahiru.webp") center / cover no-repeat;
    position: fixed; // 改为 fixed，确保覆盖整个视口
    top: 0px;
    left: 0px;
    z-index: 1000000; // 提高 z-index，确保在 HTML loading-box (999999) 之上
    font-size: 16px;

    .loading-veil {
      position: absolute;
      inset: 0;
      z-index: -1;
      background:
        radial-gradient(circle at 13% 22%, rgb(255 255 255 / 72%), transparent 30%),
        linear-gradient(180deg, rgb(255 255 255 / 6%), rgb(48 76 58 / 14%));
      backdrop-filter: saturate(.94) brightness(1.02);
      animation: loading-scene-breathe 2.6s ease-in-out infinite alternate;
    }

    .loading-card {
      position: absolute;
      left: clamp(34px, 10vw, 170px);
      top: 50%;
      width: min(430px, calc(100vw - 68px));
      padding: 30px 34px;
      border: 1px solid rgb(110 145 113 / 34%);
      border-radius: 24px;
      color: #344d3c;
      background: rgb(255 253 244 / 70%);
      box-shadow: 0 24px 60px rgb(53 77 59 / 16%), inset 0 0 0 1px rgb(255 255 255 / 72%);
      backdrop-filter: blur(13px);
      transform: translateY(-50%);

      .loading-kicker {
        display: block;
        margin-bottom: 11px;
        color: #7b987d;
        font: 700 11px/1.2 Georgia, serif;
        letter-spacing: .22em;
      }

      h2 {
        margin: 0;
        font: 700 clamp(24px, 2.4vw, 34px)/1.35 "STKaiti", "KaiTi", serif;
        letter-spacing: .08em;
      }

      p {
        margin: 14px 0 0;
        color: #64776a;
        font: 500 14px/1.8 "STKaiti", "KaiTi", serif;
      }

      .loading-line {
        position: relative;
        overflow: hidden;
        width: 100%;
        height: 3px;
        margin-top: 20px;
        border-radius: 999px;
        background: rgb(113 148 116 / 18%);

        i {
          position: absolute;
          inset: 0 auto 0 0;
          width: 42%;
          border-radius: inherit;
          background: linear-gradient(90deg, transparent, #82a283 36%, #e8b8bd 78%, transparent);
          animation: loading-line-travel 1.25s ease-in-out infinite;
        }
      }
    }
  }
}

@keyframes loading-scene-breathe {
  from { opacity: .72; transform: scale(1); }
  to { opacity: 1; transform: scale(1.018); }
}

@keyframes loading-line-travel {
  from { transform: translateX(-120%); }
  to { transform: translateX(340%); }
}

@keyframes breath {
  from {
    opacity: 0.7;
  }
  25% {
    opacity: 0.9;
  }
  50% {
    opacity: 1;
  }
  75% {
    opacity: 0.9;
  }
  to {
    opacity: 0.7;
  }
}

// Loading 过渡动画 - 优化为无过渡，避免闪烁
// 因为 HTML loading-box 和 Vue loading 需要无缝衔接
.loading-fade-enter-active {
  transition: opacity .2s ease;
}

.loading-fade-leave-active {
  transition: opacity 0.3s ease; // 离开时使用过渡，平滑消失
}

.loading-fade-enter-from {
  opacity: 0;
}

.loading-fade-leave-to {
  opacity: 0;
}

@media (max-width: 700px) {
  #app .loading {
    align-items: flex-end;
    background-position: 62% center;

    .loading-card {
      left: 20px;
      right: 20px;
      top: auto;
      bottom: 54px;
      width: auto;
      padding: 22px 24px;
      transform: none;
    }
  }
}
</style>
