<template>
  <div class="about-container">
    <!-- 顶部背景 -->
    <div
      style="animation: header-effect 2s"
      :style="{ background: `${changeBgState}` }"
      class="background-image background-image-changeBg"
    ></div>

    <!-- 信封场景（未完全展开前显示） -->
    <div v-if="envelopeStage !== 'opened'" class="envelope-scene" :class="{ 'scene-fading': envelopeStage === 'sliding' }">
      <div class="envelope-card">
        <div
          class="envelope"
          role="button"
          tabindex="0"
          aria-label="打开信封"
          :class="{ 
            'is-opening': envelopeStage === 'opening',
            'is-sliding': envelopeStage === 'sliding' 
          }"
          @click="openEnvelope"
          @keydown.enter.prevent="openEnvelope"
          @keydown.space.prevent="openEnvelope"
        >
          <img
            class="envelope-state-art"
            :src="envelopeStage === 'closed' ? aboutEnvelope : aboutEnvelopeOpen"
            alt="真昼主题信封"
          />
        </div>
        
        <div class="envelope-hint" :class="{ 'hint-hide': envelopeStage !== 'closed' }">
          戳一下信封，解锁一只野生的开发者
        </div>
        
        <div class="envelope-actions" :class="{ 'actions-hide': envelopeStage !== 'closed' }">
          <button type="button" class="open-btn" @click="openEnvelope">
            <img :src="aboutOpenIcon" alt="" />拆开看看
          </button>
          <button type="button" class="skip-btn" @click="skipEnvelope">
            <img :src="aboutSkipIcon" alt="" />直接阅读
          </button>
        </div>
      </div>
    </div>

    <!-- 主体信件内容 -->
    <div class="main">
      <Transition name="letter-fade">
        <div v-if="envelopeStage === 'opened' || envelopeStage === 'sliding'" class="letter-layout">
          <!-- 头部装饰 -->
          <div class="letter-header">
            <div class="avatar-wrapper">
              <img :src="avatarSrc" alt="博主头像" />
            </div>
            <h1 class="letter-title">你好，见字如面。</h1>
            <div class="letter-subtitle">—— {{ displayName }} 写给同路人的一封自我介绍信</div>
          </div>

          <!-- 信件内容主体 -->
          <div class="letter-content">
            <section class="letter-section">
              <p>
                如果你是误打误撞点进来的，那也算一种缘分。
                世界这么大，网页这么多，偏偏你在这一页停了下来，那我就认真介绍一下自己，像深夜路边摊上，给刚落座的人递过去一双筷子，顺手把那盏被晚风吹得轻轻晃动的小灯，也往你这边拨近一点。
              </p>
              <p>
                我是 <span class="highlight">{{ displayName }}</span>，2006 年出生，现在是一个读计算机科学的大三学生。
                年纪不算大，心事倒攒了不少，像电脑里没来得及整理的文件夹，乱糟糟地堆着，却每一个都和我有关。白天在人群里走着，看起来和谁都一样，到了夜里才会觉得，原来自己心里也藏着很多还没说出口的风声。
              </p>
              <p>
                我喜欢那些能让我在剧里看见不同生活与人生的经典作品，不太偏爱千篇一律的肥皂剧和单纯靠颜值撑起来的剧，喜欢把纸质的言情小说和历史悬疑一本本收进书架，也喜欢一点点存钱，认真规划着去更远的地方，想看看地图之外的风、街道、日落和陌生人的口音。
                有时候我会铺开宣纸练毛笔字，看墨一点点洇开，像心事慢慢落稳；有时候就把手指搁在键盘上写代码，听见键帽敲下去的声音，像雨点掉在窗台。一个人安安静静，也能把日子过得很满。
              </p>
            </section>

            <section class="letter-section">
              <div class="section-badge">最后一排的风</div>
              <div class="section-body">
                <div class="text-wrapper">
                  <p>
                    说实话，我并不认同学校里很多不合理的课程安排。
                    在我眼里，真正还有点价值的，只有实训。除此之外，很多课讲的技术早就落了灰，剩下的大多是空泛的理论，像食堂里那碗看着冒热气、喝进嘴里却寡淡得很的汤，暖不了胃，也提不起精神。
                  </p>
                  <p>
                    所以大多数时候，我坐在教室里，却不把注意力交给讲台。
                    老师在前面讲，我在下面写自己的项目代码，补前沿技术，背英语单词，偶尔也会被 ddl 追得满楼跑，狼狈地把作业赶完。
                    要是碰上那种管得松、不点名的课，我就干脆逃掉，把时间留给自己真正想学的东西。比起按部就班地配合一套陈旧的节奏，我更想把时间花在能让我长出骨头和翅膀的地方。毕竟青春就这么几年，我不想把它们都耗在昏昏欲睡的教室和一页页注定会过时的 PPT 上。
                  </p>
                </div>
                  <div class="polaroid-wrapper right">
                    <div class="polaroid-card">
                      <div class="polaroid-img">
                        <!-- 你可以替换为你自己拍的天空/教室图片 -->
                        <img src="../assets/file/p1.jpg" alt="生活碎片" />
                      </div>
                      <div class="polaroid-caption">黑马程序员 永远的神</div>
                    </div>
                  </div>
              </div>
            </section>

            <section class="letter-section">
              <div class="section-badge">夜里不肯认输的人</div>
              <div class="section-body">
                  <div class="polaroid-wrapper left">
                    <div class="polaroid-card">
                      <div class="polaroid-img">
                        <img src="../assets/file/p2.jpg" alt="生活碎片" />
                      </div>
                      <div class="polaroid-caption">喜欢晚上写代码</div>
                    </div>
                  </div>
                <div class="text-wrapper">
                  <p>
                    我这个人有点偏执，尤其是在代码面前。
                    一旦开始调试 bug，或者埋头做项目功能更新，我就会像被按下某个开关，整个人彻底扎进去。时间会变钝，窗外会变暗，走廊里说笑的人声也慢慢散掉，手机被我丢在一边，连肚子饿和喉咙干都能一起忘掉。
                  </p>
                  <p>
                    我不靠咖啡，也能硬撑着一路熬到凌晨。
                    看着报错一行行消失，看着想要的功能终于被我从空白里拽出来，那种感觉很难形容，像在一条很长很黑的巷子里，终于摸到了灯的开关。世界还是那个世界，可我会突然觉得，今晚没白过。等到天边刚露出一点白，我坐在屏幕前，像刚从一场无人知晓的战役里活着走出来。
                  </p>
                </div>
              </div>
            </section>

            <section class="letter-section">
              <div class="section-badge">纸页里的月光</div>
              <div class="section-body">
                <div class="text-wrapper">
                  <p>
                    我从初中开始读言情小说，算下来，不下百本。
                    那些书陪我走过很多无聊的黄昏和难熬的夜晚，也把我变成了一个对爱情始终抱着理想主义的人。直到现在，我依然愿意相信，喜欢一个人这件事，应该像小说里写的那样认真、干净、带一点笨拙的勇敢。不是烟花似的热闹，而是天冷时有人记得给你留一碗热汤，回头时总有一盏灯是为你亮着。
                  </p>
                  <p>
                    我偏爱张嘉佳的文字，因为他总能从最普通的生活里，捞出一点亮，一点暖，一点让人鼻子发酸却又舍不得放下的东西。
                    可能也是因为这样，我到现在还是单身狗一枚。不是没人路过，只是我总觉得，真正想等的那个人，不该随便将就。
                  </p>
                  <p>
                    在陌生人面前，我更像 INFJ，安静、内敛，习惯把情绪藏好。
                    可一旦熟了，我又会变成 ENFJ，话多起来，热闹起来，像冬天里突然被人拧开的暖气。
                  </p>
                </div>
                  <div class="polaroid-wrapper right">
                    <div class="polaroid-card">
                      <div class="polaroid-img">
                        <!-- 你可以替换为你自己拍的书本/咖啡图片 -->
                        <img src="../assets/file/p3.jpg" alt="生活碎片" />
                      </div>
                      <div class="polaroid-caption">老张终于出新书啦</div>
                    </div>
                  </div>
              </div>
            </section>

            <section class="letter-section">
              <div class="section-badge">心里那场小雨</div>
              <div class="section-body">
                  <div class="polaroid-wrapper left">
                    <div class="polaroid-card">
                      <div class="polaroid-img">
                        <img src="../assets/file/p4.jpg" alt="生活碎片" />
                      </div>
                      <div class="polaroid-caption">慢慢打捞属于自己的光</div>
                    </div>
                  </div>
                <div class="text-wrapper">
                  <p>
                    我偶尔会敏感。别人一句漫不经心的评价，一个略带迟疑的眼神，都可能让我在心里反复琢磨好多天。
                    明明表面上看起来没什么，心里却会偷偷起风。可我也总能很快把自己劝回来，像把散落一地的纸张重新摞整齐，继续往前走。
                  </p>
                  <p>
                    我也会在深夜里迷茫，会悄悄担心未来，会怀疑自己走的路到底算不算正确。
                    有时候窗外只剩几盏零星的路灯，我盯着天花板，会突然觉得未来像一条很长的路，雾很重，看不清终点。只是第二天醒来，太阳照进来，键盘还在，待完成的代码还在，那些担忧就会先被我轻轻放到一边。因为我知道，少年人的莽撞也好，偏执也好，柔软和忐忑也好，都是我身上真实的一部分。它们让我跌跌撞撞，也让我一点点长成现在的样子。
                  </p>
                </div>
              </div>
            </section>

            <section class="letter-section">
              <div class="section-body">
                <div class="text-wrapper">
                  <div class="quote-box">
                    <p>“这个世界太吵，别听，别看，别管，然后往前走。”</p>
                    <p>“莫道桑榆晚，为霞尚满天。”</p>
                  </div>
                  <p>
                    这两句话，我是真的很喜欢。
                    前一句像在我耳边轻轻按住那些慌张，让我别被外面的喧闹拽走；后一句又像傍晚天边慢慢烧起来的霞光，提醒我晚一点没关系，绕一点也没关系，只要还在往前走，很多答案都会在路上长出来。
                  </p>
                  <p>
                    如果你愿意，欢迎去
                    <router-link class="letter-link" to="/message">留言板</router-link>
                    随便聊两句。最近在忙什么、遇到了什么问题，或者只是来打个招呼都可以。我看到后会认真回复。
                  </p>
                </div>
              </div>
              <div class="letter-footer">
                <p>愿我们都能在平凡的烟火里，慢慢打捞到属于自己的光。</p>
                <p class="signature">Eliauk</p>
                <p class="date">写于一个很普通、也很想变好的夜晚</p>
              </div>
            </section>

            <!-- 数据展示 -->
            <div class="letter-statistics">
              <div class="stat-item">
                <span class="stat-label">总有缘人</span>
                <span class="stat-value">{{ totalSum }}</span>
              </div>
              <div class="stat-item">
                <span class="stat-label">今日电波</span>
                <span class="stat-value">{{ todaySum }}</span>
              </div>
              <div class="stat-item">
                <span class="stat-label">今日访客</span>
                <span class="stat-value">{{ userToday }}</span>
              </div>
            </div>
          </div>
        </div>
      </Transition>
    </div>


  </div>
</template>

<script setup lang="ts">
import { ref, computed, onBeforeUnmount, onMounted, nextTick } from "vue";
import { useStore } from "@/stores";
import aboutEnvelope from "@/assets/theme/mahiru/v3/about-envelope.webp";
import aboutEnvelopeOpen from "@/assets/theme/mahiru/v4/about-envelope-open.webp";
import aboutOpenIcon from "@/assets/theme/mahiru/v3/about-open.png";
import aboutSkipIcon from "@/assets/theme/mahiru/v3/about-skip.png";

const store = useStore();

const changeBgState = computed(() => store.changeBg);
const webInfoRaw = computed(
  () => store.webInfo as { avatar?: string; webName?: string } | null | undefined
);
const pageViewRaw = computed(
  () =>
    store.pageView as
      | {
          total_sum?: number | string;
          today_sum?: number | string;
          data?: { today?: { users?: unknown[] } };
        }
      | null
      | undefined
);

const avatarSrc = computed(() => webInfoRaw.value?.avatar || "/normal.png");
const displayName = computed(() => webInfoRaw.value?.webName || "Eliauk");

const totalSum = computed<number>(() => {
  const value = Number(pageViewRaw.value?.total_sum ?? 0);
  return Number.isFinite(value) ? value : 0;
});
const todaySum = computed<number>(() => {
  const value = Number(pageViewRaw.value?.today_sum ?? 0);
  return Number.isFinite(value) ? value : 0;
});
const userToday = computed<number>(() => {
  const length = pageViewRaw.value?.data?.today?.users?.length;
  return typeof length === "number" && length >= 0 ? length : 0;
});

// closed: 初始状态 -> opening: 翻开信封盖 -> sliding: 信纸抽出并淡出背景 -> opened: 完全展示信件
type EnvelopeStage = "closed" | "opening" | "sliding" | "opened";
const envelopeStage = ref<EnvelopeStage>("closed");

let timer1: number | undefined;
let timer2: number | undefined;



// 滚动观察器
let observer: IntersectionObserver | null = null;

const setupObserver = () => {
  observer = new IntersectionObserver(
    (entries) => {
      entries.forEach((entry) => {
        if (entry.isIntersecting) {
          entry.target.classList.add("visible");
          // 如果只想触发一次，可以解除观察
          // observer?.unobserve(entry.target);
        }
      });
    },
    { threshold: 0.15, rootMargin: "0px 0px -50px 0px" }
  );

  document.querySelectorAll(".letter-section").forEach((el) => {
    observer?.observe(el);
  });
};

const openEnvelope = (): void => {
  if (envelopeStage.value !== "closed") return;
  
  // 第一阶段：翻开信封盖
  envelopeStage.value = "opening";
  
  // 第二阶段：信纸开始抽出，背景准备淡出
  timer1 = window.setTimeout(() => {
    envelopeStage.value = "sliding";
    
    // 第三阶段：动画结束，正式进入信件页面
    timer2 = window.setTimeout(() => {
      envelopeStage.value = "opened";
      window.scrollTo({ top: 0, behavior: "smooth" });
      nextTick(() => {
        setupObserver();
      });
    }, 800); // 等待信纸抽出动画和淡出动画完成
    
  }, 600); // 等待翻盖动画完成
};

const skipEnvelope = (): void => {
  if (timer1 !== undefined) window.clearTimeout(timer1);
  if (timer2 !== undefined) window.clearTimeout(timer2);
  envelopeStage.value = "opened";
  window.scrollTo({ top: 0, behavior: "smooth" });
  nextTick(() => {
    setupObserver();
  });
};

onBeforeUnmount(() => {
  if (timer1 !== undefined) window.clearTimeout(timer1);
  if (timer2 !== undefined) window.clearTimeout(timer2);
  if (observer) {
    observer.disconnect();
    observer = null;
  }
});
</script>

<style lang="scss" scoped>
.about-container {
  background: var(--background);
  min-height: 100vh;

  /* ================== 信封场景动画 ================== */
  .envelope-scene {
    position: fixed;
    inset: 0;
    display: grid;
    place-items: center;
    z-index: 30;
    background: radial-gradient(1200px 600px at 20% 15%, rgba(59, 130, 246, 0.22), transparent 55%),
      radial-gradient(900px 500px at 80% 30%, rgba(168, 85, 247, 0.22), transparent 55%),
      rgba(0, 0, 0, 0.18);
    backdrop-filter: blur(14px) saturate(140%);
    padding: 24px;
    transition: opacity 0.8s ease, backdrop-filter 0.8s ease;

    &.scene-fading {
      opacity: 0;
      backdrop-filter: blur(0px);
      pointer-events: none;
    }
  }

  .envelope-card {
    width: min(460px, 100%);
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    perspective: 1000px; /* 为 3D 翻转提供空间感 */
  }

  /* 信封容器主体 */
  .envelope {
    width: 100%;
    height: 280px;
    position: relative;
    background-size: cover;
    background-position: center;
    border-radius: 18px;
    cursor: pointer;
    user-select: none;
    transition: transform 0.3s cubic-bezier(0.34, 1.56, 0.64, 1);
    transform-style: preserve-3d;
    
    &:hover:not(.is-opening):not(.is-sliding) {
      transform: translateY(-5px) rotate(1deg);
    }
    &:active:not(.is-opening):not(.is-sliding) {
      transform: translateY(2px) scale(0.98);
    }
  }

  .envelope:not(.is-opening):not(.is-sliding) {
    .envelope-back, .envelope-front, .envelope-flap, .envelope-paper { opacity: 0; }
  }

  .envelope.is-opening, .envelope.is-sliding {
    background-image: none !important;
  }

  /* 信封背面（底层） */
  .envelope-back {
    position: absolute;
    inset: 0;
    background: #fdfbf7;
    border-radius: 12px;
    box-shadow: 0 20px 40px rgba(0, 0, 0, 0.15), inset 0 0 40px rgba(0,0,0,0.02);
    border: 1px solid #eaeaea;
  }

  /* 夹在中间的信纸 */
  .envelope-paper {
    position: absolute;
    left: 15px;
    right: 15px;
    bottom: 10px;
    height: 250px;
    background: #fff;
    border-radius: 8px;
    box-shadow: 0 -5px 15px rgba(0,0,0,0.05);
    padding: 24px 20px;
    z-index: 2; /* 在背面之上，正面之下 */
    transition: transform 0.8s cubic-bezier(0.4, 0, 0.2, 1);
    
    .paper-header {
      display: flex;
      align-items: center;
      gap: 12px;
      margin-bottom: 20px;
      
      .paper-avatar {
        width: 40px;
        height: 40px;
        border-radius: 50%;
        overflow: hidden;
        border: 2px solid var(--blue5);
        img { width: 100%; height: 100%; object-fit: cover; }
      }
      .paper-title {
        font-weight: 800;
        color: var(--darkBlue);
        font-size: 1.1rem;
      }
    }
    
    .paper-lines {
      display: flex;
      flex-direction: column;
      gap: 12px;
      .p-line {
        height: 8px;
        background: #f0f0f0;
        border-radius: 4px;
        width: 100%;
        &.short { width: 60%; }
      }
    }
  }

  /* 信纸抽出动画 */
  .envelope.is-sliding .envelope-paper {
    transform: translateY(-160px) scale(1.05);
    box-shadow: 0 15px 30px rgba(0,0,0,0.1);
  }

  /* 信封正面遮挡部分（由底部三角形和左右多边形构成） */
  .envelope-front {
    position: absolute;
    inset: 0;
    z-index: 3; /* 盖在信纸上面 */
    background: #fdfbf7;
    border-radius: 12px;
    /* 裁剪出信封正面的折叠形状 */
    clip-path: polygon(0 0, 0 100%, 100% 100%, 100% 0, 50% 60%);
    box-shadow: inset 0 2px 10px rgba(0,0,0,0.03);
    
    &::before {
      /* 模拟信封边缘的阴影折痕 */
      content: "";
      position: absolute;
      inset: 0;
      background: linear-gradient(135deg, rgba(0,0,0,0.02) 0%, transparent 50%, rgba(0,0,0,0.02) 100%);
    }

    .envelope-stamp {
      position: absolute;
      right: 20px;
      top: 20px;
      padding: 6px 12px;
      border: 2px solid var(--red);
      color: var(--red);
      font-weight: 900;
      font-size: 0.8rem;
      border-radius: 4px;
      transform: rotate(12deg);
      opacity: 0.8;
      letter-spacing: 1px;
    }

    .envelope-address {
      position: absolute;
      bottom: 30px;
      left: 30px;
      .line {
        font-family: monospace;
        color: #555;
        font-size: 0.9rem;
        margin-top: 4px;
        font-weight: 600;
      }
    }
  }

  /* 信封翻盖（顶部三角形） */
  .envelope-flap {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: 65%;
    background: #f7f5f0;
    z-index: 4; /* 最上层 */
    clip-path: polygon(0 0, 100% 0, 50% 100%);
    transform-origin: top center;
    transition: transform 0.6s cubic-bezier(0.4, 0, 0.2, 1), z-index 0s 0.3s;
    filter: drop-shadow(0 4px 6px rgba(0,0,0,0.1));
  }

  /* 翻开盖子动画：翻转到背面 */
  .envelope.is-opening .envelope-flap,
  .envelope.is-sliding .envelope-flap {
    transform: rotateX(180deg);
    z-index: 1; /* 翻开后垫到最底层去，让信纸能抽出来 */
  }

  /* 底部按钮和提示区 */
  .envelope-hint {
    margin-top: 24px;
    color: #fff;
    font-weight: 600;
    text-shadow: 0 2px 4px rgba(0,0,0,0.3);
    letter-spacing: 1px;
    transition: opacity 0.3s, transform 0.3s;
    
    &.hint-hide {
      opacity: 0;
      transform: translateY(10px);
    }
  }

  .envelope-actions {
    margin-top: 16px;
    display: flex;
    gap: 16px;
    width: 100%;
    transition: opacity 0.3s, transform 0.3s;
    
    &.actions-hide {
      opacity: 0;
      transform: translateY(10px);
      pointer-events: none;
    }

    button {
      flex: 1;
      height: 44px;
      border-radius: 22px;
      font-weight: 800;
      cursor: pointer;
      border: none;
      transition: all 0.2s;
      display: inline-flex;
      align-items: center;
      justify-content: center;
      gap: 8px;

      img { width: 34px; height: 34px; object-fit: contain; }
    }

    .open-btn {
      background: #fff;
      color: var(--darkBlue);
      box-shadow: 0 4px 15px rgba(255,255,255,0.2);
      &:hover { transform: translateY(-2px); box-shadow: 0 6px 20px rgba(255,255,255,0.3); }
    }

    .skip-btn {
      background: transparent;
      border: 2px solid rgba(255,255,255,0.6);
      color: #fff;
      &:hover { background: rgba(255,255,255,0.1); }
    }
  }


  /* ================== 信件主体排版 ================== */
  .main {
    margin: 0 auto;
    padding: 80px 20px;
    display: flex;
    justify-content: center;
    align-items: flex-start;
  }

  .letter-layout {
    width: 100%;
    max-width: 800px;
    background: var(--maxMaxWhiteMask);
    backdrop-filter: blur(20px) saturate(180%);
    border-radius: 20px;
    padding: 60px 80px;
    box-shadow: 0 20px 50px rgba(0, 0, 0, 0.08);
    position: relative;
    border: 1px solid var(--gray1);
    
    /* 纸张质感纹理 */
    background-image: url("data:image/svg+xml,%3Csvg width='100' height='100' viewBox='0 0 100 100' xmlns='http://www.w3.org/2000/svg'%3E%3Cfilter id='noise'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='0.8' numOctaves='4' stitchTiles='stitch'/%3E%3C/filter%3E%3Crect width='100' height='100' filter='url(%23noise)' opacity='0.03'/%3E%3C/svg%3E");

    &::before {
      content: "";
      position: absolute;
      top: 0;
      left: 0;
      right: 0;
      height: 6px;
      background: linear-gradient(90deg, var(--blue5), var(--purple5), var(--red));
      border-radius: 20px 20px 0 0;
    }
  }

  .letter-header {
    text-align: center;
    margin-bottom: 50px;

    .avatar-wrapper {
      width: 110px;
      height: 110px;
      margin: 0 auto 20px;
      border-radius: 50%;
      padding: 4px;
      background: linear-gradient(135deg, var(--blue5), var(--purple5));
      box-shadow: 0 10px 25px rgba(59, 130, 246, 0.3);
      transition: transform 0.3s;

      &:hover { transform: rotate(10deg) scale(1.05); }

      img {
        width: 100%;
        height: 100%;
        border-radius: 50%;
        object-fit: cover;
        border: 3px solid white;
      }
    }

    .letter-title {
      font-size: 2.4rem;
      font-weight: 900;
      color: var(--darkBlue);
      margin-bottom: 10px;
      letter-spacing: 1px;
    }

    .letter-subtitle {
      font-size: 1.05rem;
      color: var(--black6);
      opacity: 0.8;
      font-weight: 600;
    }
  }

  .letter-content {
    .letter-section {
      margin-bottom: 45px;
      position: relative;
      opacity: 0;
      transform: translateY(30px);
      transition: opacity 0.8s cubic-bezier(0.2, 0.8, 0.2, 1), transform 0.8s cubic-bezier(0.2, 0.8, 0.2, 1);

      &.visible {
        opacity: 1;
        transform: translateY(0);
      }

      .section-badge {
        display: inline-block;
        padding: 6px 14px;
        background: linear-gradient(135deg, var(--blue5), var(--purple5));
        color: white;
        font-size: 0.9rem;
        border-radius: 8px;
        margin-bottom: 20px;
        font-weight: 700;
        box-shadow: 0 4px 12px rgba(59, 130, 246, 0.25);
        transform: skewX(-5deg);
      }

      p {
        font-size: 1.12rem;
        line-height: 1.85;
        color: var(--black6);
        margin-bottom: 20px;
        text-align: justify;
      }

      .highlight {
        color: var(--blue5);
        font-weight: 900;
        padding: 0 4px;
        background: rgba(59, 130, 246, 0.1);
        border-radius: 4px;
      }

      .quote-box {
        background: var(--favoriteBg);
        padding: 25px 30px;
        border-radius: 12px;
        margin: 30px 0;
        border-left: 6px solid var(--purple5);
        position: relative;
        
        &::before {
          content: '"';
          position: absolute;
          top: -10px;
          left: 15px;
          font-size: 4rem;
          color: var(--purple5);
          opacity: 0.2;
          font-family: serif;
        }

        p {
          font-weight: 700;
          color: var(--darkBlue);
          font-size: 1.15rem;
          margin-bottom: 12px;
          &:last-child { margin-bottom: 0; }
        }
      }

      /* 拍立得照片墙及正文排版样式 */
      .section-body {
        display: flex;
        gap: 30px;
        align-items: flex-start;
        
        .text-wrapper {
          flex: 1;
          min-width: 0;
        }
      }

      .polaroid-wrapper {
        width: 240px;
        flex-shrink: 0;
        z-index: 10;
        margin-top: 10px;
        
        &.right {
          transform: rotate(3deg);
        }
        
        &.left {
          transform: rotate(-2deg);
        }

        .polaroid-card {
          background: #fff;
          padding: 12px 12px 25px 12px;
          box-shadow: 0 8px 20px rgba(0, 0, 0, 0.08), 0 2px 4px rgba(0, 0, 0, 0.04);
          border: 1px solid #f0f0f0;
          transition: all 0.4s cubic-bezier(0.2, 0.8, 0.2, 1);
          cursor: pointer;

          &:hover {
            transform: scale(1.05) rotate(0deg) translateY(-5px);
            box-shadow: 0 15px 30px rgba(0, 0, 0, 0.12), 0 5px 10px rgba(0, 0, 0, 0.05);
            z-index: 20;
          }

          .polaroid-img {
            width: 100%;
            height: 200px;
            background: #f8f8f8;
            overflow: hidden;
            border: 1px solid #eee;
            
            img {
              width: 100%;
              height: 100%;
              object-fit: cover;
              transition: transform 0.5s;
            }
          }

          &:hover .polaroid-img img {
            transform: scale(1.03);
          }

          .polaroid-caption {
            margin-top: 15px;
            text-align: center;
            font-family: "Brush Script MT", "STKaiti", cursive, serif;
            font-size: 1.2rem;
            color: #444;
            letter-spacing: 1px;
          }
        }
      }

      .letter-list {
        margin: 15px 0 0;
        padding-left: 20px;
        display: grid;
        gap: 15px;

        li {
          color: var(--black6);
          line-height: 1.7;
          font-size: 1.05rem;
          position: relative;
          padding-left: 10px;
          
          &::marker {
            color: var(--blue5);
          }
          
          strong {
            color: var(--darkBlue);
            font-weight: 800;
          }
        }
      }
    }

    .letter-footer {
      margin-top: 60px;
      text-align: right;
      border-top: 2px dashed var(--gray2);
      padding-top: 35px;

      p {
        margin-bottom: 8px;
        color: var(--black6);
        font-weight: 600;
      }

      .signature {
        font-size: 2.2rem;
        font-family: "Brush Script MT", "STKaiti", cursive, serif;
        font-weight: 800;
        color: var(--darkBlue);
        margin: 15px 0;
        transform: rotate(-3deg);
        display: inline-block;
      }

      .date {
        opacity: 0.6;
        font-size: 0.95rem;
      }
    }
  }

  .letter-statistics {
    display: flex;
    justify-content: center;
    gap: 50px;
    margin-top: 60px;
    padding-top: 35px;
    background: linear-gradient(to right, transparent, rgba(0,0,0,0.03), transparent);
    border-radius: 10px;
    flex-wrap: wrap;

    .stat-item {
      display: flex;
      flex-direction: column;
      align-items: center;

      .stat-label {
        font-size: 0.85rem;
        margin-bottom: 8px;
        color: var(--black6);
        font-weight: 600;
        text-transform: uppercase;
      }

      .stat-value {
        font-size: 1.6rem;
        font-weight: 900;
        color: var(--blue5);
        text-shadow: 0 2px 4px rgba(59, 130, 246, 0.2);
      }
    }
  }

  .letter-link {
    color: var(--blue5);
    font-weight: 800;
    text-decoration: underline;
    text-decoration-style: wavy;
    text-underline-offset: 4px;
    transition: all 0.3s;
    &:hover {
      color: var(--purple5);
      background: rgba(168, 85, 247, 0.1);
      padding: 0 4px;
      border-radius: 4px;
    }
  }
}

/* 主信件淡入动画 */
.letter-fade-enter-active {
  transition: opacity 0.8s ease, transform 0.8s cubic-bezier(0.2, 0.8, 0.2, 1);
  transition-delay: 0.2s; /* 稍微延迟等待信封场景消失 */
}
.letter-fade-enter-from {
  opacity: 0;
  transform: translateY(40px) scale(0.98);
}



@media screen and (max-width: 768px) {
  .about-container {
    .main { padding: 30px 15px; }
    .letter-layout { padding: 40px 25px; }
    .letter-header .letter-title { font-size: 1.8rem; }
    .letter-content .letter-section {
      p { font-size: 1.05rem; }
      .section-body {
        flex-direction: column;
        gap: 20px;
      }
      .polaroid-wrapper {
        width: 100%;
        float: none !important;
        margin: 0 auto 20px !important;
        transform: rotate(0) !important;
      }
    }
    .letter-statistics { gap: 30px; }
  }
}
/* A single matched artwork is used for each state so the envelope never changes material mid-animation. */
.envelope-card {
  width: min(620px, calc(100vw - 36px));
}

.envelope {
  width: 100%;
  height: auto;
  aspect-ratio: 3 / 2;
  padding: 0;
  overflow: hidden;
  border-radius: 24px;
  background: transparent !important;
  box-shadow: 0 24px 70px rgb(52 78 59 / 24%);
}

.envelope-state-art {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 700ms cubic-bezier(.22, .8, .25, 1), opacity 450ms ease, filter 450ms ease;
}

.envelope.is-opening .envelope-state-art {
  transform: scale(1.018) translateY(-4px);
  filter: saturate(1.04) brightness(1.02);
}

.envelope.is-sliding .envelope-state-art {
  transform: translateY(-42px) scale(.985);
  opacity: 0;
}

.letter-layout {
  position: relative;
  width: min(1080px, calc(100vw - 46px));
  margin-inline: auto;
  padding: clamp(52px, 7vw, 86px) clamp(34px, 8vw, 92px);
  border: 1px solid rgb(137 160 132 / 48%);
  border-radius: 4px;
  background:
    linear-gradient(90deg, transparent 0 52px, rgb(184 120 116 / 10%) 52px 53px, transparent 53px),
    repeating-linear-gradient(0deg, rgb(151 169 143 / 7%) 0 1px, transparent 1px 34px),
    radial-gradient(circle at 8% 4%, rgb(230 190 195 / 16%), transparent 20%),
    #fffdf6;
  box-shadow: 0 28px 80px rgb(65 84 66 / 15%), inset 0 0 0 10px rgb(255 255 255 / 60%), inset 0 0 0 11px rgb(137 160 132 / 18%);
}

.letter-layout::before,
.letter-layout::after {
  content: "\2740";
  position: absolute;
  color: rgb(199 147 139 / 48%);
  font-size: 28px;
}

.letter-layout::before { top: 18px; left: 20px; }
.letter-layout::after { right: 20px; bottom: 18px; transform: rotate(18deg); }

.about-container .letter-header {
  position: relative;
  margin-bottom: 52px;
  padding-bottom: 34px;
  border-bottom: 1px solid rgb(120 151 123 / 28%);
}

.about-container .letter-header::after {
  content: "";
  position: absolute;
  left: 50%;
  bottom: -4px;
  width: 66px;
  height: 7px;
  transform: translateX(-50%);
  background: radial-gradient(circle, #c68d91 0 2px, transparent 2.5px) 0 0 / 11px 7px repeat-x;
}

.about-container .letter-header .avatar-wrapper {
  width: 92px;
  height: 92px;
  padding: 5px;
  background: linear-gradient(145deg, #d8bd7d, #fff4c9 45%, #9f7b42);
  box-shadow: 0 10px 28px rgb(108 82 48 / 20%);
}

.about-container .letter-header .letter-title {
  color: #3f5748;
  font-family: "STKaiti", "KaiTi", serif;
  font-size: clamp(30px, 4vw, 44px);
  font-weight: 700;
  letter-spacing: .12em;
}

.about-container .letter-header .letter-subtitle {
  color: #78867a;
  font-family: "STKaiti", "KaiTi", serif;
  font-weight: 500;
}

.about-container .letter-content .letter-section {
  margin-bottom: 54px;
}

.about-container .letter-content .letter-section .section-badge {
  position: relative;
  padding: 0 0 7px 24px;
  border-radius: 0;
  color: #55705d;
  background: transparent;
  box-shadow: none;
  font-family: "STKaiti", "KaiTi", serif;
  font-size: 18px;
  font-weight: 700;
  transform: none;
}

.about-container .letter-content .letter-section .section-badge::before {
  content: "\2767";
  position: absolute;
  left: 0;
  top: -2px;
  color: #bd7e84;
  font-size: 22px;
}

.letter-content .letter-section p {
  color: #435247;
  margin-bottom: 24px;
  font-family: "Noto Serif SC", "Songti SC", "SimSun", serif;
  font-size: 17px;
  line-height: 2.05;
  letter-spacing: .035em;
  text-indent: 2em;
}

.about-container .letter-content .quote-box {
  padding: 28px 34px;
  border: 0;
  border-left: 4px solid #91aa90;
  border-radius: 2px;
  background: linear-gradient(90deg, rgb(231 239 226 / 78%), rgb(255 253 246 / 35%));
  box-shadow: inset 0 0 0 1px rgb(120 151 123 / 16%);
}

.about-container .letter-content .quote-box p {
  color: #486151;
  font-family: "STKaiti", "KaiTi", serif;
  text-indent: 0;
}

.about-container .letter-content .polaroid-card {
  border-color: #e2dbca !important;
  background: #fffaf0 !important;
  box-shadow: 0 12px 26px rgb(70 75 60 / 13%) !important;
}

.about-container .letter-content .highlight {
  color: #9b5e66 !important;
  background: linear-gradient(transparent 62%, rgb(225 182 187 / 30%) 62%) !important;
}

.about-container .letter-footer {
  margin-top: 72px;
  padding: 38px 32px 8px;
  border-top: 1px solid rgb(120 151 123 / 36%);
  background: linear-gradient(180deg, rgb(238 243 233 / 35%), transparent);
}

.about-container .letter-footer .signature {
  color: #3f5748;
  font-size: 38px;
  text-shadow: 0 1px 0 #fff;
}

.about-container .letter-statistics {
  margin-top: 48px;
  padding: 26px 0 0;
  border-top: 1px dashed rgb(120 151 123 / 38%);
  background: transparent;
}

.about-container .letter-statistics .stat-value {
  color: #66816b;
  font-family: "STKaiti", "KaiTi", serif;
  text-shadow: none;
}

@media (max-width: 700px) {
  .letter-layout {
    width: calc(100vw - 24px);
    padding: 44px 22px;
    background: repeating-linear-gradient(0deg, rgb(151 169 143 / 7%) 0 1px, transparent 1px 31px), #fffdf6;
  }
  .letter-content .letter-section p { font-size: 15px; line-height: 1.95; }
}
</style>

<style scoped lang="scss">
/* 正文使用自然手写体，保留原有 Eliauk 签名的独立样式。 */
.about-container .letter-content {
  font-family: "STKaiti", "KaiTi", "FangSong", "Noto Serif SC", serif;
}

.about-container .letter-content .letter-section p,
.about-container .letter-content .letter-list li,
.about-container .letter-content .quote-box p {
  font-family: "STKaiti", "KaiTi", "FangSong", "Noto Serif SC", serif;
  font-size: 18px;
  line-height: 2.08;
  letter-spacing: .045em;
}

@media (max-width: 700px) {
  .about-container .letter-content .letter-section p,
  .about-container .letter-content .letter-list li,
  .about-container .letter-content .quote-box p { font-size: 16px; }
}
</style>
