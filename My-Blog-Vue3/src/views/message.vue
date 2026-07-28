<template>
  <div class="message-wall-page">
    <div
      class="background-image background-image-changeBg message-wall-background"
      :style="{ background: `${changeBgState}` }"
    ></div>

    <main class="message-wall-shell">
      <header class="wall-heading">
        <div>
          <span class="wall-heading-mark">✦</span>
          <h1>留言墙</h1>
          <p>把想说的话写下来，我会认真读完每一张便利贴。</p>
        </div>
        <img :src="messageImage" alt="椎名真昼主题插画" />
      </header>

      <section class="composer" aria-label="发布留言">
        <template v-if="currentUser">
          <img
            class="composer-avatar"
            :src="currentUser.avatar || $constant.defaultAvatar"
            :alt="`${currentUser.username}的头像`"
          />
          <div class="composer-main">
            <div class="composer-user">
              <strong>{{ currentUser.username }}</strong>
              <span>登录用户</span>
            </div>
            <textarea
              v-model="messageContent"
              maxlength="64"
              rows="3"
              placeholder="写下一句想留在这里的话……"
              @keydown.ctrl.enter="submitMessage"
            ></textarea>
            <div class="composer-footer">
              <span>{{ messageContent.length }} / 64 · Ctrl + Enter 可发布</span>
              <button :disabled="submitting || !messageContent.trim()" @click="submitMessage">
                {{ submitting ? "正在贴上…" : "贴上留言" }}
              </button>
            </div>
          </div>
        </template>
        <template v-else>
          <div class="login-callout">
            <span class="login-callout-icon">✉</span>
            <div>
              <strong>登录后留下你的便利贴</strong>
              <p>留言会显示你的昵称与头像，也方便你在本站继续交流。</p>
            </div>
            <button @click="router.push({ path: '/user' })">去登录</button>
          </div>
        </template>
      </section>

      <section class="note-section" aria-live="polite">
        <div class="note-section-title">
          <h2>墙上的留言</h2>
          <span>共 {{ total }} 张便利贴</span>
        </div>

        <div v-if="loading" class="wall-state">正在整理墙上的便利贴…</div>
        <div v-else-if="notes.length === 0" class="wall-state">这里还很安静，来贴上第一张留言吧。</div>
        <div v-else class="note-grid">
          <article
            v-for="note in notes"
            :key="note.id"
            class="sticky-note"
            :style="noteStyle(note.id)"
          >
            <span class="note-tape" aria-hidden="true"></span>
            <p>{{ note.message }}</p>
            <footer>
              <div class="note-author">
                <img :src="note.avatar || $constant.defaultAvatar" alt="" />
                <span>{{ note.username }}</span>
              </div>
              <time :datetime="note.createTime">{{ formatDate(note.createTime) }}</time>
            </footer>
          </article>
        </div>

        <el-pagination
          v-if="total > size"
          class="wall-pagination"
          background
          layout="prev, pager, next"
          :current-page="current"
          :page-size="size"
          :total="total"
          @current-change="changePage"
        />
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, type CSSProperties } from "vue";
import { useRouter } from "vue-router";
import api from "@/api";
import { useStore } from "@/stores";
import { useGlobalProperties } from "@/composables/useGlobalProperties";
import { notifySuccess, notifyWarning } from "@/utils/notify";
import type { TreeHole } from "@/types";
import messageImage from "@/assets/theme/mahiru/v2/message-wall-v2.webp";

const store = useStore();
const router = useRouter();
const { $constant } = useGlobalProperties();

const changeBgState = computed(() => store.changeBg);
const currentUser = computed(() => store.currentUser);
const messageContent = ref("");
const notes = ref<TreeHole[]>([]);
const total = ref(0);
const current = ref(1);
const size = 12;
const loading = ref(false);
const submitting = ref(false);

const notePalette = ["#e2eddc", "#f2e9c9", "#d6e5d1", "#f5dfe3", "#e9efdc", "#eee3ca"];

onMounted(() => getNotes(1));

const getNotes = async (page = current.value): Promise<void> => {
  if (loading.value) return;
  loading.value = true;
  current.value = page;
  try {
    const res = await api.getMessageWallList({ current: current.value, size });
    notes.value = res.list || [];
    total.value = res.totalCount || 0;
  } finally {
    loading.value = false;
  }
};

const changePage = async (page: number): Promise<void> => {
  await getNotes(page);
  document.querySelector(".note-section")?.scrollIntoView({ behavior: "smooth", block: "start" });
};

const submitMessage = async (): Promise<void> => {
  const message = messageContent.value.trim();
  if (!currentUser.value) {
    notifyWarning("请先登录后再留言");
    router.push({ path: "/user" });
    return;
  }
  if (!message) {
    notifyWarning("请先写下留言内容");
    return;
  }

  submitting.value = true;
  try {
    await api.saveTreeHole({ message });
    await getNotes(1);
    messageContent.value = "";
    notifySuccess("留言已经贴到墙上啦");
  } finally {
    submitting.value = false;
  }
};

const noteStyle = (id: number): CSSProperties => {
  const rotation = ((id * 7) % 7) - 3;
  return {
    "--note-color": notePalette[id % notePalette.length],
    "--note-rotation": `${rotation}deg`,
  } as CSSProperties;
};

const formatDate = (value: string): string => {
  if (!value) return "";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value.slice(0, 10);
  return new Intl.DateTimeFormat("zh-CN", { year: "numeric", month: "2-digit", day: "2-digit" }).format(date);
};
</script>

<style lang="scss" scoped>
.message-wall-page {
  min-height: 100vh;
  position: relative;
  overflow: hidden;
  padding: 86px 24px 80px;
  background: #eef4e9;

  .message-wall-background {
    position: fixed;
    inset: 0;
    opacity: 0.12;
    filter: saturate(0.55) brightness(1.2);
  }
}

.message-wall-shell {
  width: min(1180px, 100%);
  margin: 0 auto;
  position: relative;
  z-index: 2;
}

.wall-heading {
  height: 230px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  overflow: hidden;
  padding: 28px 42px;
  border-radius: 28px 28px 10px 10px;
  border: 1px solid rgb(120 151 123 / 48%);
  background:
    linear-gradient(90deg, rgb(255 253 247 / 96%) 0%, rgb(242 247 237 / 91%) 52%, transparent 74%),
    #fffdf9;
  box-shadow: 0 18px 50px rgb(65 99 75 / 13%);

  > div {
    position: relative;
    z-index: 2;
  }

  .wall-heading-mark {
    color: #78977b;
    font-size: 22px;
  }

  h1 {
    margin: 8px 0 12px;
    color: #405247;
    font-family: "STKaiti", "KaiTi", serif;
    font-size: clamp(36px, 5vw, 58px);
    font-weight: 500;
    letter-spacing: 5px;
  }

  p {
    margin: 0;
    color: #66766b;
    font-size: 15px;
  }

  > img {
    width: 44%;
    height: 260px;
    margin-right: -42px;
    object-fit: cover;
    object-position: center 42%;
    mask-image: linear-gradient(90deg, transparent, #000 32%);
  }
}

.composer {
  margin: 22px 0 34px;
  padding: 24px;
  display: flex;
  gap: 18px;
  border: 1px solid rgb(120 151 123 / 44%);
  border-radius: 12px;
  background: rgb(255 253 249 / 92%);
  box-shadow: 0 14px 35px rgb(65 99 75 / 10%);

  .composer-avatar {
    width: 56px;
    height: 56px;
    flex: 0 0 auto;
    border: 3px solid #fff;
    border-radius: 50%;
    object-fit: cover;
    box-shadow: 0 6px 18px rgb(65 99 75 / 18%);
  }

  .composer-main {
    flex: 1;
  }

  .composer-user {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-bottom: 10px;

    strong { color: #405247; }
    span { color: #809084; font-size: 12px; }
  }

  textarea {
    width: 100%;
    resize: vertical;
    min-height: 84px;
    padding: 14px 16px;
    color: #405247;
    line-height: 1.7;
    border: 1px solid #cbdac8;
    border-radius: 10px;
    outline: none;
    background: #fffcfa;

    &:focus {
      border-color: #78977b;
      box-shadow: 0 0 0 3px rgb(120 151 123 / 16%);
    }
  }

  .composer-footer {
    margin-top: 12px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    color: #a09296;
    font-size: 12px;

    button,
    .login-callout button {
      border: 1px solid #78977b;
      border-radius: 999px;
      padding: 10px 22px;
      color: #fff;
      background: linear-gradient(135deg, #8daa8e, #68856b);
      box-shadow: 0 8px 18px rgb(65 99 75 / 19%);

      &:disabled { opacity: 0.45; }
    }
  }
}

.login-callout {
  width: 100%;
  display: grid;
  grid-template-columns: auto 1fr auto;
  align-items: center;
  gap: 18px;

  .login-callout-icon {
    width: 54px;
    height: 54px;
    display: grid;
    place-items: center;
    border-radius: 50%;
    color: #41634b;
    background: #dfeade;
    font-size: 22px;
  }

  strong { color: #405247; }
  p { margin: 6px 0 0; color: #7c8c80; font-size: 13px; }
  button {
    border: 1px solid #78977b;
    border-radius: 999px;
    padding: 10px 24px;
    color: #fff;
    background: #78977b;
  }
}

.note-section {
  padding: 34px clamp(20px, 4vw, 48px) 46px;
  border-radius: 10px 10px 28px 28px;
  border: 1px solid rgb(120 151 123 / 45%);
  background:
    radial-gradient(circle at 20% 0%, rgb(255 255 255 / 82%), transparent 34%),
    linear-gradient(120deg, rgb(237 244 232 / 97%), rgb(253 249 240 / 97%));
  box-shadow: inset 0 0 40px rgb(65 99 75 / 8%), 0 24px 60px rgb(65 99 75 / 13%);

  .note-section-title {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    margin-bottom: 34px;
    border-bottom: 1px solid rgb(120 151 123 / 34%);
    padding-bottom: 14px;

    h2 { margin: 0; color: #405247; font-family: "STKaiti", "KaiTi", serif; font-weight: 500; }
    span { color: #7c8c80; font-size: 13px; }
  }
}

.note-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 34px 26px;
}

.sticky-note {
  min-height: 210px;
  padding: 35px 22px 18px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  position: relative;
  transform: rotate(var(--note-rotation));
  color: #5e5b58;
  background:
    linear-gradient(145deg, rgb(255 255 255 / 18%), transparent 55%),
    var(--note-color);
  box-shadow: 0 14px 22px rgb(95 77 68 / 17%);
  transition: transform 0.25s ease, box-shadow 0.25s ease;

  &:hover {
    transform: rotate(0) translateY(-6px);
    box-shadow: 0 20px 30px rgb(95 77 68 / 21%);
    z-index: 2;
  }

  .note-tape {
    width: 68px;
    height: 23px;
    position: absolute;
    left: 50%;
    top: -9px;
    transform: translateX(-50%) rotate(-2deg);
    background: rgb(255 255 255 / 52%);
    box-shadow: 0 1px 3px rgb(94 78 65 / 8%);
  }

  > p {
    margin: 0;
    white-space: pre-wrap;
    word-break: break-word;
    font-family: "STKaiti", "KaiTi", serif;
    font-size: 17px;
    line-height: 1.9;
  }

  footer {
    margin-top: 20px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    color: rgb(92 83 82 / 70%);
    font-size: 11px;
  }

  .note-author {
    display: flex;
    align-items: center;
    min-width: 0;
    gap: 7px;

    img { width: 24px; height: 24px; border-radius: 50%; object-fit: cover; }
    span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  }
}

.wall-state {
  padding: 70px 20px;
  text-align: center;
  color: #958784;
}

.wall-pagination { margin-top: 42px; justify-content: center; }

@media (max-width: 900px) {
  .note-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .wall-heading > img { width: 52%; }
}

@media (max-width: 600px) {
  .message-wall-page { padding: 70px 12px 55px; }
  .wall-heading { height: 205px; padding: 24px; }
  .wall-heading > img { width: 62%; margin-right: -24px; opacity: 0.62; }
  .wall-heading p { max-width: 210px; }
  .composer { padding: 18px 14px; }
  .composer-avatar { display: none; }
  .composer-footer { align-items: flex-end; gap: 10px; }
  .login-callout { grid-template-columns: auto 1fr; }
  .login-callout button { grid-column: 1 / -1; }
  .note-section { padding: 28px 16px 38px; }
  .note-grid { grid-template-columns: 1fr; gap: 28px; }
  .sticky-note { min-height: 190px; }
}
</style>
