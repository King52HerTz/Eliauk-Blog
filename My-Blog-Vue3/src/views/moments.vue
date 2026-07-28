<template>
  <div class="moments-page">
    <div class="background-image background-image-changeBg" :style="{ background: changeBgState }"></div>

    <section class="moments-header">
      <div class="header-copy">
        <span>MAHIRU'S MOMENTS</span>
        <h1>说说</h1>
        <p>把日常里值得记住的一瞬，沿着时间慢慢收进这里。</p>
      </div>
      <div class="header-art" :style="{ backgroundImage: `url(${momentsHero})` }" aria-hidden="true"></div>
    </section>

    <main ref="feedRef" class="moments-feed">
      <div class="timeline-line" aria-hidden="true"></div>
      <article v-for="item in moments" :key="item.id" class="moment-entry">
        <div class="timeline-avatar">
          <el-avatar :size="54" :src="item.avatar || webInfo.avatar" />
        </div>
        <div class="moment-body">
          <header class="moment-author">
            <strong>{{ item.username || webInfo.webName }}</strong>
            <time>{{ formatTime(item.createTime) }}</time>
          </header>
          <p v-if="item.content" class="moment-content">{{ item.content }}</p>
          <div v-if="item.imageUrls?.length" class="moment-images" :class="`count-${Math.min(item.imageUrls.length, 4)}`">
            <el-image v-for="url in item.imageUrls" :key="url" :src="url" fit="cover"
              :preview-src-list="item.imageUrls" preview-teleported />
          </div>

          <div class="moment-meta">
            <span>{{ shortDate(item.createTime) }}</span>
            <div class="moment-actions">
              <button :class="{ liked: item.liked }" @click="likeMoment(item)">
                <span aria-hidden="true">♡</span>{{ item.liked ? "取消" : "赞" }}
              </button>
              <button @click="toggleComments(item)"><span aria-hidden="true">◇</span>评论</button>
            </div>
          </div>

          <section v-if="item.likers?.length || expanded[item.id]" class="social-panel">
            <div v-if="item.likers?.length" class="liker-list">
              <span aria-hidden="true">♥</span>
              <b v-for="(liker, index) in item.likers" :key="liker.userId">
                {{ liker.username }}<i v-if="index < item.likers.length - 1">、</i>
              </b>
            </div>
            <div v-if="expanded[item.id]" class="moment-comments">
              <div v-for="comment in comments[item.id] || []" :key="comment.id" class="comment-row">
                <b>{{ comment.username }}：</b><span>{{ comment.content }}</span>
              </div>
              <div v-if="currentUser" class="comment-compose">
                <el-input v-model="commentDraft[item.id]" maxlength="500" placeholder="留下一句温柔的回应…"
                  @keyup.enter="submitComment(item)" />
                <button @click="submitComment(item)">发送</button>
              </div>
              <button v-else class="login-tip" @click="router.push('/user')">登录后参与评论</button>
            </div>
          </section>
        </div>
      </article>

      <div v-if="!moments.length" class="moments-empty">这里还很安静，第一条说说会从后台悄悄出现。</div>
      <el-pagination v-if="pagination.total > pagination.size" background layout="prev, pager, next"
        :current-page="pagination.current" :page-size="pagination.size" :total="pagination.total"
        @current-change="changePage" />
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { useStore } from "@/stores";
import api from "@/api";
import { notifySuccess, notifyWarning } from "@/utils/notify";
import type { Moment, MomentComment } from "@/types";
import momentsHero from "@/assets/theme/mahiru/v3/moments-hero.webp";

const store = useStore();
const router = useRouter();
const currentUser = computed(() => store.currentUser);
const webInfo = computed(() => store.webInfo);
const changeBgState = computed(() => store.changeBg);
const feedRef = ref<HTMLElement | null>(null);
const moments = ref<Moment[]>([]);
const expanded = ref<Record<number, boolean>>({});
const comments = ref<Record<number, MomentComment[]>>({});
const commentDraft = ref<Record<number, string>>({});
const pagination = ref({ current: 1, size: 6, total: 0 });

const loadMoments = async () => {
  const res = await api.getMomentList({ current: pagination.value.current, size: pagination.value.size });
  moments.value = (res.list || []).map((item) => ({ ...item, likers: item.likers || [] }));
  pagination.value.total = res.totalCount || 0;
};

const likeMoment = async (item: Moment) => {
  if (!currentUser.value) {
    notifyWarning("登录后才能点赞哦");
    router.push({ path: "/user", query: { redirect: "/moments" } });
    return;
  }
  const result = await api.toggleMomentLike(item.id);
  item.liked = result.liked;
  item.likeCount = result.likeCount;
  item.likers = result.likers || [];
};

const toggleComments = async (item: Moment) => {
  expanded.value[item.id] = !expanded.value[item.id];
  if (expanded.value[item.id] && !comments.value[item.id]) comments.value[item.id] = await api.getMomentComments(item.id);
};

const submitComment = async (item: Moment) => {
  const content = (commentDraft.value[item.id] || "").trim();
  if (!content) return;
  const comment = await api.addMomentComment(item.id, content);
  comments.value[item.id] = [...(comments.value[item.id] || []), comment];
  commentDraft.value[item.id] = "";
  item.commentCount += 1;
  notifySuccess("评论已经贴上啦");
};

const changePage = async (page: number) => {
  pagination.value.current = page;
  expanded.value = {};
  await loadMoments();
  feedRef.value?.scrollIntoView({ behavior: "smooth", block: "start" });
};

const formatTime = (value: string) => new Date(value).toLocaleString("zh-CN", { hour12: false });
const shortDate = (value: string) => new Date(value).toLocaleDateString("zh-CN", { month: "long", day: "numeric" });
onMounted(loadMoments);
</script>

<style scoped lang="scss">
.moments-page { min-height: 100vh; padding: 92px 0 90px; color: #405348; }
.moments-header {
  position: relative; z-index: 1; width: min(1180px, calc(100% - 40px)); height: 246px; margin: 0 auto 44px;
  overflow: hidden; display: grid; grid-template-columns: 1fr 46%; border: 1px solid rgb(120 151 123 / 38%);
  border-radius: 28px; background: rgb(255 253 247 / 92%); box-shadow: 0 20px 55px rgb(65 99 75 / 12%);
}
.header-copy { display: flex; flex-direction: column; justify-content: center; padding: 38px 54px; }
.header-copy span { color: #9a7968; font-size: 11px; font-weight: 800; letter-spacing: .22em; }
.header-copy h1 { margin: 8px 0; color: #405348; font: 900 44px/1.1 "STKaiti", "KaiTi", serif; letter-spacing: .16em; }
.header-copy p { margin: 0; color: #748578; line-height: 1.8; }
.header-art { background-size: cover; background-position: center 45%; mask-image: linear-gradient(90deg, transparent, #000 18%); }
.moments-feed { position: relative; z-index: 1; width: min(820px, calc(100% - 32px)); margin: auto; padding-left: 4px; }
.timeline-line { position: absolute; left: 31px; top: 18px; bottom: 70px; width: 1px; background: linear-gradient(#bfceb9, #d8b9b3, transparent); }
.moment-entry { position: relative; display: grid; grid-template-columns: 64px minmax(0, 1fr); gap: 18px; padding-bottom: 42px; }
.timeline-avatar { position: relative; z-index: 2; width: 58px; height: 58px; display: grid; place-items: center; border: 3px solid #fffdf7; border-radius: 50%; box-shadow: 0 8px 22px rgb(65 99 75 / 16%); }
.moment-body { min-width: 0; padding: 21px 23px; border: 1px solid rgb(120 151 123 / 30%); border-radius: 6px 22px 22px; background: rgb(255 253 248 / 94%); box-shadow: 0 15px 40px rgb(64 83 72 / 9%); }
.moment-author { display: flex; align-items: baseline; justify-content: space-between; gap: 12px; }
.moment-author strong { color: #54705b; font-size: 17px; }
.moment-author time { color: #94a097; font-size: 11px; }
.moment-content { margin: 14px 0 16px; white-space: pre-wrap; color: #35483c; font-size: 16px; line-height: 1.85; }
.moment-images { width: min(510px, 100%); display: grid; grid-template-columns: repeat(3, 1fr); gap: 6px; }
.moment-images .el-image { width: 100%; aspect-ratio: 1; overflow: hidden; border-radius: 4px; }
.moment-images.count-1 { grid-template-columns: minmax(0, 420px); }
.moment-images.count-1 .el-image { aspect-ratio: 4 / 3; }
.moment-images.count-2, .moment-images.count-4 { grid-template-columns: repeat(2, 1fr); }
.moment-meta { display: flex; align-items: center; justify-content: space-between; margin-top: 14px; color: #96a099; font-size: 12px; }
.moment-actions { display: flex; gap: 7px; }
.moment-actions button { border: 0; border-radius: 5px; padding: 7px 11px; color: #506b58; background: #edf3e9; cursor: pointer; font-weight: 700; }
.moment-actions button span { margin-right: 5px; }.moment-actions .liked { color: #b45f69; background: #f8e7e8; }
.social-panel { position: relative; margin-top: 10px; padding: 9px 12px; border-radius: 5px; background: #f0f4ed; }
.social-panel::before { content: ""; position: absolute; top: -6px; right: 54px; border-width: 0 7px 7px; border-style: solid; border-color: transparent transparent #f0f4ed; }
.liker-list { color: #55705d; line-height: 1.7; }.liker-list > span { margin-right: 7px; color: #b7666f; }.liker-list b { font-weight: 700; }.liker-list i { font-style: normal; }
.moment-comments { margin-top: 7px; border-top: 1px solid #dae4d7; padding-top: 7px; }
.comment-row { padding: 4px 0; color: #435448; line-height: 1.6; }.comment-row b { color: #55705d; }
.comment-compose { display: flex; gap: 8px; margin-top: 10px; }.comment-compose button { border: 0; border-radius: 8px; padding: 0 17px; color: white; background: #78977b; cursor: pointer; }
.login-tip { margin-top: 7px; border: 0; color: #6a876f; background: transparent; cursor: pointer; }
.moments-empty { padding: 78px 20px; text-align: center; border: 1px dashed #c8d7c4; border-radius: 22px; background: rgb(255 253 248 / 88%); }
.el-pagination { justify-content: center; margin-top: 12px; }
@media (max-width: 700px) {
  .moments-page { padding-top: 72px; }
  .moments-header { height: 218px; grid-template-columns: 58% 42%; margin-bottom: 30px; }
  .header-copy { padding: 24px; }.header-copy h1 { font-size: 34px; }.header-copy p { font-size: 13px; }.header-art { background-position: 62% center; }
  .moment-entry { grid-template-columns: 46px minmax(0, 1fr); gap: 10px; }.timeline-line { left: 23px; }.timeline-avatar { width: 44px; height: 44px; }.timeline-avatar :deep(.el-avatar) { width: 40px !important; height: 40px !important; }
  .moment-body { padding: 16px 14px; }.moment-author { display: block; }.moment-author time { display: block; margin-top: 4px; }
}
</style>
