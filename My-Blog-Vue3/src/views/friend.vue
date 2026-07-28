<template>
  <div class="friend-container">
    <!-- 背景图片 -->
    <div
      style="animation: header-effect 2s"
      :style="{ background: `${changeBgState}` }"
      class="background-image background-image-changeBg"
    ></div>
    <!-- 封面 -->
    <div class="friend-head myCenter" :style="{ backgroundImage: `url(${friendHero})` }">
      <h1>友链</h1>
    </div>
    <div class="friend-wrap">
      <div class="friend-main">
        <section class="friend-apply-section shadow-box">
          <div class="friend-form-heading">
            <span class="friend-form-badge">申请友链</span>
            <h2>先收下我的小名片，再把你的小站递给我</h2>
          </div>
          <div class="friend-overview-grid">
            <section class="self-card-section">
              <div class="compact-panel-title">
                <span aria-hidden="true">❀</span>
                <h3>本站信息</h3>
              </div>
              <div class="self-card">
                <div class="self-card-main">
                  <img class="self-card-avatar" :src="blogLinkCard.avatar" alt="Eliauk's Blog 头像" />
                  <div class="self-card-intro">
                    <h2>{{ blogLinkCard.title }}</h2>
                    <p>{{ blogLinkCard.introduction }}</p>
                  </div>
                </div>
                <div class="self-card-list">
                  <div class="self-card-item">
                    <span class="item-label">名称</span>
                    <div class="item-value">{{ blogLinkCard.title }}</div>
                    <button class="item-button" @click="copyField('名称', blogLinkCard.title)">复制</button>
                  </div>
                  <div class="self-card-item">
                    <span class="item-label">简介</span>
                    <div class="item-value">{{ blogLinkCard.introduction }}</div>
                    <button class="item-button" @click="copyField('简介', blogLinkCard.introduction)">复制</button>
                  </div>
                  <div class="self-card-item">
                    <span class="item-label">链接</span>
                    <div class="item-value">{{ blogLinkCard.url }}</div>
                    <button class="item-button" @click="copyField('链接', blogLinkCard.url)">复制</button>
                  </div>
                  <div class="self-card-item">
                    <span class="item-label">头像</span>
                    <div class="item-value">{{ blogLinkCard.avatar }}</div>
                    <button class="item-button" @click="copyField('头像', blogLinkCard.avatar)">复制</button>
                  </div>
                </div>
                <div class="self-card-actions">
                  <button class="card-action primary-action" @click="copyAllFriendInfo">一键复制全部信息</button>
                  <button class="card-action secondary-action" @click="openSelfBlog">打开博客</button>
                </div>
              </div>
            </section>

            <section class="friend-form-tip">
              <div class="compact-panel-title">
                <span aria-hidden="true">❀</span>
                <h3>交换说明</h3>
              </div>
              <div class="exchange-note">
                <p>欢迎认真做内容、保持更新的小站交换友链。</p>
                <p>申请前请先将本站添加到你的友情链接中。</p>
                <p>提交后会进入审核，通常会在 3 天内处理。</p>
                <p>审核结果和未通过理由可以在下方随时查看。</p>
              </div>
              <figure class="exchange-illustration">
                <img :src="friendExchangeNote" alt="真昼在庭院里认真写友链来信" />
              </figure>
            </section>
          </div>

          <!-- 添加友链 -->
          <div class="friend-envelope-column">
            <div class="envelope-column-header">
              <div>
                <span class="self-card-badge">留下你的网站</span>
                <h3>把你的小站写进这封来信</h3>
              </div>
              <p>保留现有登录校验，提交后仍会进入站长审核流程。</p>
            </div>
            <button v-if="!letterOpen" type="button" class="matched-envelope closed-envelope" @click="letterOpen = true">
              <img :src="friendEnvelopeClosed" alt="真昼主题友链申请信封" />
              <span>轻触信封，写下友链申请</span>
            </button>
            <div v-else class="matched-envelope open-envelope">
              <img class="open-envelope-art" :src="friendEnvelope" alt="打开的真昼主题友链信封" />
              <img class="open-envelope-front" :src="friendEnvelope" alt="" aria-hidden="true" />
              <button type="button" class="close-letter" aria-label="收起申请信" @click="letterOpen = false">×</button>
              <div class="envelope-content">
                <div class="letter-heading">
                  <h3>有朋自远方来</h3>
                  <p>请把你的小站信息写进这封信里</p>
                </div>
                <form class="friend-letter-form" @submit.prevent="submitFriend">
                  <label class="letter-field">
                    <span>名称</span>
                    <el-input maxlength="30" v-model="friend.title" placeholder="你的博客名称" />
                  </label>
                  <label class="letter-field">
                    <span>简介</span>
                    <el-input maxlength="120" v-model="friend.introduction" placeholder="一句话介绍你的小站" />
                  </label>
                  <div class="letter-field-grid">
                    <label class="letter-field">
                      <span>封面</span>
                      <el-input maxlength="200" v-model="friend.cover" placeholder="https://…" />
                    </label>
                    <label class="letter-field">
                      <span>头像</span>
                      <el-input maxlength="200" v-model="friend.friendAvatar" placeholder="https://…" />
                    </label>
                  </div>
                  <label class="letter-field">
                    <span>网址</span>
                    <el-input maxlength="200" v-model="friend.url" placeholder="https://example.com" />
                  </label>
                  <div class="letter-submit-row">
                    <small>请填写以 http 或 https 开头的有效地址</small>
                    <button type="submit" class="letter-submit">提交申请</button>
                  </div>
                </form>
                <img class="friend-mahiru-strip" :src="friendStrip" alt="真昼与樱花透明装饰条" />
                <button type="button" class="status-jump status-jump-after-strip" @click="goToApplicationStatus">查看审核状态</button>
              </div>
            </div>
          </div>
          <section id="friend-application-status" class="application-status-panel">
            <div class="status-panel-head">
              <div><h3>友链申请审核状态</h3><small>登录用户可在这里查看审核进度和站长回复。</small></div>
              <button v-if="currentUser" @click="getMyApplications">刷新状态</button>
            </div>
            <div v-if="currentUser && myApplications.length" class="application-list">
              <div v-for="item in myApplications" :key="item.id" class="application-row">
                <div><strong>{{ item.title }}</strong><small>{{ item.url }}</small></div>
                <el-tag :type="item.reviewStatus === 'approved' ? 'success' : item.reviewStatus === 'rejected' ? 'danger' : 'warning'">
                  {{ item.reviewStatus === 'approved' ? '已通过' : item.reviewStatus === 'rejected' ? '未通过' : '审核中' }}
                </el-tag>
                <p v-if="item.reviewStatus === 'rejected' && item.reviewReason">站长说明：{{ item.reviewReason }}</p>
              </div>
            </div>
            <p v-else-if="currentUser" class="status-empty">还没有提交过友链申请。</p>
            <div v-else class="status-login-prompt">
              <span>登录后即可查看“审核中 / 已通过 / 未通过”状态，以及未通过的具体理由。</span>
              <button type="button" @click="router.push('/user')">登录查看</button>
            </div>
          </section>
        </section>
        <hr />
        <h2 class="friend-thanks-title"><i class="fa fa-address-card"></i>特别鸣谢</h2>
        <card
          class="recommendFriend"
          :resourcePathList="thanksFriendList"
          @clickResourcePath="clickFriend"
        />
        <h2 class="friend-title"><i class="fa fa-chain"></i>友情链接</h2>
        <card :resourcePathList="friendList" @clickResourcePath="clickFriend" />
      </div>
    </div>
  </div>
</template>
<script setup lang="ts">
import { notifySuccess, notifyWarning } from "@/utils/notify";
import api from "@/api";
import { ref, onMounted, defineAsyncComponent, computed, watch, type Ref, type ComputedRef } from "vue";
import { useStore } from "@/stores";
import { useRouter } from "vue-router";
import { useFormValidation } from "@/composables/useFormValidation";
import type { ResourcePath, GetResourcePathListParams, SaveResourcePathParams } from "@/types";
import friendHero from "@/assets/theme/mahiru/v3/friend-hero.webp";
import friendEnvelope from "@/assets/theme/mahiru/v5/friend-envelope-open.webp";
import friendEnvelopeClosed from "@/assets/theme/mahiru/v5/friend-envelope-closed.webp";
import friendStrip from "@/assets/theme/mahiru/v7/friend-strip-transparent.png";
import friendExchangeNote from "@/assets/theme/mahiru/v14/friend-exchange-note.webp";

interface FriendForm {
  title: string;
  introduction: string;
  cover: string;
  friendAvatar: string;
  url: string;
  type: string;
}

interface PaginationParams extends GetResourcePathListParams {
  resourceType: string;
  noPagination: boolean;
}

interface BlogLinkCard {
  title: string;
  introduction: string;
  url: string;
  avatar: string;
}

const store = useStore();
const router = useRouter();
const { validateRequiredWarn, validateUrl } = useFormValidation();

const changeBgState: ComputedRef<string> = computed(() => store.changeBg);
const currentUser = computed(() => store.currentUser);
const blogLinkCard: BlogLinkCard = {
  title: "Eliauk's Blog",
  introduction: "一方天地，记录代码、生活和偶尔的奇思妙想。",
  url: "https://your-domain.example.com/",
  avatar: "https://your-image-cdn.example.com/avatar/default-avatar.jpg",
};

const card = defineAsyncComponent(() => import("./common/card.vue"));

// 获取全部友链参数
const pagination: Ref<PaginationParams> = ref({
  resourceType: "friendUrl",
  noPagination: true,
});
const friendList: Ref<ResourcePath[]> = ref([]);
const myApplications: Ref<ResourcePath[]> = ref([]);
const letterOpen = ref(false);
// 感谢友链列表（请替换为你自己的友链）
const thanksFriendList: Ref<ResourcePath[]> = ref([]);
const friend: Ref<FriendForm> = ref({
  title: "",
  introduction: "",
  cover: "",
  friendAvatar: "",
  url: "",
  type: "friendUrl",
});

onMounted(() => {
  getFriends();
  if (currentUser.value) getMyApplications();
});

watch(currentUser, (user) => { if (user) getMyApplications(); else myApplications.value = []; });


const openSelfBlog = (): void => {
  window.open(blogLinkCard.url, "_blank");
};

const copyText = async (text: string, successMessage: string): Promise<void> => {
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text);
    } else {
      const textarea = document.createElement("textarea");
      textarea.value = text;
      textarea.setAttribute("readonly", "readonly");
      textarea.style.position = "fixed";
      textarea.style.opacity = "0";
      document.body.appendChild(textarea);
      textarea.select();
      document.execCommand("copy");
      document.body.removeChild(textarea);
    }
    notifySuccess(successMessage);
  } catch {
    notifyWarning("复制失败啦，先手动复制一下这段信息吧~");
  }
};

const copyField = async (label: string, value: string): Promise<void> => {
  await copyText(value, `${label}已复制`);
};

const copyAllFriendInfo = async (): Promise<void> => {
  const allInfo = [
    `名称：${blogLinkCard.title}`,
    `简介：${blogLinkCard.introduction}`,
    `链接：${blogLinkCard.url}`,
    `头像：${blogLinkCard.avatar}`,
  ].join("\n");
  await copyText(allInfo, "本站友链信息已全部复制");
};

const submitFriend = async (): Promise<void> => {
  if (!currentUser.value?.accessToken) {
    notifyWarning("先登录，再把你的小站递给我呀~");
    return;
  }

  if (
    !validateRequiredWarn({
      [friend.value.title]: "写名称",
      [friend.value.introduction]: "写简介",
      [friend.value.cover]: "设置封面",
      [friend.value.friendAvatar]: "设置头像",
      [friend.value.url]: "写网址",
    })
  ) {
    return;
  }

  if (!validateUrl(friend.value.url, "请填写完整的有效网址，例如：http://****.com")) {
    return;
  }

  try {
    const resourcePath: SaveResourcePathParams = {
      title: friend.value.title,
      introduction: friend.value.introduction,
      cover: friend.value.cover,
      friendAvatar: friend.value.friendAvatar,
      url: friend.value.url,
      type: friend.value.type,
    };
    await api.saveResourcePath(resourcePath);
    friend.value = {
      title: "",
      introduction: "",
      cover: "",
      friendAvatar: "",
      url: "",
      type: "friendUrl",
    };
    letterOpen.value = false;
    notifySuccess("提交成功，待管理员审核！");
    await getMyApplications();
  } catch {
    /* ignored */
  }
};

const getMyApplications = async (): Promise<void> => {
  if (!currentUser.value) return;
  const res = await api.getMyFriendApplications({ current: 1, size: 20 });
  myApplications.value = res.list || [];
};

const goToApplicationStatus = (): void => {
  document.getElementById("friend-application-status")?.scrollIntoView({ behavior: "smooth", block: "center" });
};

const clickFriend = (path: string): void => {
  if (path.includes("http")) {
    window.open(path);
  }
};

const getFriends = async (): Promise<void> => {
  try {
    const res = await api.getClientResourcePathList(pagination.value);
    friendList.value = res.list || [];
  } catch {
    /* ignored */
  }
};
</script>
<style lang="scss" scoped>
.friend-container {
  .friend-head {
    height: 300px;
    position: relative;
    overflow: hidden;
    background-position: center 27%;
    background-size: cover;

    &::after {
      position: absolute;
      inset: 0;
      content: "";
      background: linear-gradient(90deg, rgb(255 253 249 / 78%), rgb(255 253 249 / 16%), rgb(202 220 235 / 18%));
    }

    h1 {
      color: #65575c;
      z-index: 10;
      margin-right: 58%;
      font-family: "STKaiti", "KaiTi", serif;
      font-weight: 500;
      font-size: 52px;
      letter-spacing: 8px;
      text-shadow: 0 2px 12px rgb(255 255 255 / 76%);
    }

    &::before {
      position: absolute;
      width: 100%;
      height: 100%;
      content: "";
    }
  }

  .friend-wrap {
    .friend-main {
      margin: 40px auto 0;
      padding: 40px;
      background: var(--background);

      h2 {
        font-size: 20px;
      }

      .friend-apply-section {
        padding: 30px;
        border-radius: 26px;
        background:
          radial-gradient(circle at 0% 0%, rgb(214 233 255 / 32%), transparent 28%),
          radial-gradient(circle at 100% 100%, rgb(196 222 255 / 30%), transparent 30%),
          linear-gradient(145deg, rgb(255 255 255 / 80%), rgb(244 249 255 / 92%));
        border: 1px solid rgb(191 216 255 / 72%);
        box-shadow:
          0 20px 45px rgb(73 115 201 / 10%),
          inset 0 1px 0 rgb(255 255 255 / 78%);
        backdrop-filter: blur(10px);

        .friend-form-heading {
          margin-bottom: 14px;

          .friend-form-badge {
            display: inline-flex;
            align-items: center;
            padding: 7px 14px;
            border-radius: 999px;
            font-size: 12px;
            font-weight: 600;
            letter-spacing: 1px;
            color: var(--blue5);
            background: linear-gradient(135deg, rgb(222 238 255 / 98%), rgb(245 249 255 / 98%));
            border: 1px solid rgb(187 214 255 / 82%);
            box-shadow: 0 8px 18px rgb(127 173 241 / 12%);
          }

          h2 {
            margin: 14px 0 0;
            color: var(--darkBlue);
            font-size: 24px;
            font-weight: 600;
          }
        }

        .friend-form-tip {
          margin: 0 0 20px;
          padding: 18px 20px;
          border-radius: 20px;
          background: linear-gradient(135deg, rgb(247 251 255 / 96%), rgb(240 246 255 / 96%));
          border: 1px solid rgb(204 225 255 / 74%);
          color: rgb(103 120 154 / 92%);
          font-size: 14px;
          line-height: 1.8;

          p {
            margin: 0;
          }

          p + p {
            margin-top: 10px;
          }
        }

        .self-card-section {
          margin-bottom: 24px;
          padding: 0;
          border: none;
          box-shadow: none;
          background: transparent;

          .self-card-header {
            margin-bottom: 18px;
            display: flex;
            align-items: center;
            justify-content: space-between;
            gap: 16px;

            .self-card-badge {
              display: inline-flex;
              align-items: center;
              padding: 7px 14px;
              border-radius: 999px;
              font-size: 12px;
              font-weight: 600;
              letter-spacing: 1px;
              color: var(--blue5);
              background: linear-gradient(135deg, rgb(222 238 255 / 98%), rgb(245 249 255 / 98%));
              border: 1px solid rgb(187 214 255 / 82%);
              box-shadow: 0 8px 18px rgb(127 173 241 / 12%);
            }

            p {
              margin: 0;
              color: rgb(103 123 160 / 92%);
              line-height: 1.7;
              font-size: 13px;
              text-align: right;
              max-width: 420px;
            }
          }

          .self-card {
            padding: 26px;
            border-radius: 24px;
            position: relative;
            overflow: hidden;
            background:
              radial-gradient(circle at top right, rgb(168 208 255 / 24%), transparent 30%),
              linear-gradient(145deg, rgb(255 255 255 / 97%), rgb(243 248 255 / 95%));
            border: 1px solid rgb(194 218 255 / 78%);
            box-shadow:
              0 14px 34px rgb(109 151 224 / 10%),
              inset 0 1px 0 rgb(255 255 255 / 76%);

            &::before {
              position: absolute;
              top: 0;
              left: 0;
              width: 100%;
              height: 5px;
              content: "";
              background: linear-gradient(
                90deg,
                rgb(130 177 242 / 96%),
                var(--blue2),
                rgb(192 224 255 / 96%)
              );
            }

            &::after {
              position: absolute;
              right: 22px;
              top: 22px;
              width: 54px;
              height: 54px;
              border-radius: 18px;
              content: "";
              background: linear-gradient(135deg, rgb(231 242 255 / 96%), rgb(244 249 255 / 55%));
              border: 1px solid rgb(202 224 255 / 75%);
              transform: rotate(12deg);
              opacity: 0.7;
            }

            .self-card-main {
              display: flex;
              align-items: center;
              gap: 20px;
              margin-bottom: 22px;
              padding-bottom: 20px;
              border-bottom: 1px solid rgb(198 220 255 / 72%);
              position: relative;
              z-index: 1;

              .self-card-avatar {
                width: 92px;
                height: 92px;
                border-radius: 26px;
                object-fit: cover;
                flex-shrink: 0;
                border: 3px solid rgb(255 255 255 / 95%);
                box-shadow:
                  0 16px 32px rgb(78 121 206 / 15%),
                  0 0 0 1px rgb(191 216 255 / 85%);
              }

              .self-card-intro {
                h2 {
                  margin: 0 0 8px;
                  color: var(--darkBlue);
                  font-size: 26px;
                  font-weight: 600;
                  letter-spacing: 0.4px;
                  text-shadow: 0 1px 0 rgb(255 255 255 / 65%);
                }

                p {
                  margin: 0;
                  color: rgb(96 115 149 / 92%);
                  line-height: 1.9;
                  font-size: 15px;
                }
              }
            }

            .self-card-list {
              display: grid;
              gap: 13px;
              position: relative;
              z-index: 1;

              .self-card-item {
                display: grid;
                grid-template-columns: 56px minmax(0, 1fr) 68px;
                align-items: center;
                gap: 12px;
                padding: 14px 15px;
                border-radius: 18px;
                background: linear-gradient(135deg, rgb(250 252 255 / 96%), rgb(241 247 255 / 96%));
                border: 1px solid rgb(205 224 255 / 74%);
                transition: transform 0.25s ease, border-color 0.25s ease, box-shadow 0.25s ease;

                &:hover {
                  transform: translateY(-2px);
                  border-color: rgb(170 204 255 / 96%);
                  box-shadow: 0 10px 22px rgb(90 132 208 / 11%);
                }

                .item-label {
                  color: var(--blue5);
                  font-size: 13px;
                  font-weight: 600;
                }

                .item-value {
                  color: rgb(70 91 128 / 95%);
                  font-size: 14px;
                  line-height: 1.7;
                  word-break: break-all;
                }

                .item-button {
                  height: 34px;
                  border: 1px solid rgb(186 212 255 / 92%);
                  border-radius: 999px;
                  cursor: pointer;
                  color: var(--blue5);
                  background: linear-gradient(135deg, rgb(235 244 255 / 98%), rgb(224 237 255 / 98%));
                  transition: all 0.25s ease;

                  &:hover {
                    transform: translateY(-1px);
                    border-color: var(--blue2);
                    box-shadow: 0 8px 14px rgb(113 160 233 / 12%);
                    background: linear-gradient(135deg, rgb(225 239 255 / 98%), rgb(214 232 255 / 98%));
                  }
                }
              }
            }

            .self-card-actions {
              margin-top: 18px;
              display: flex;
              gap: 12px;
              flex-wrap: wrap;
              position: relative;
              z-index: 1;
              padding-top: 4px;

              .card-action {
                border: 1px solid transparent;
                border-radius: 999px;
                padding: 11px 18px;
                cursor: pointer;
                font-size: 14px;
                font-weight: 500;
                letter-spacing: 0.2px;
                transition: all 0.25s ease;

                &:hover {
                  transform: translateY(-1px);
                }
              }

              .primary-action {
                color: var(--white);
                background: linear-gradient(135deg, rgb(104 155 231 / 98%), var(--blue2));
                box-shadow: 0 10px 20px rgb(90 132 208 / 18%);
              }

              .secondary-action {
                color: var(--blue5);
                border-color: rgb(186 212 255 / 92%);
                background: linear-gradient(135deg, rgb(241 247 255 / 98%), rgb(233 242 255 / 98%));
              }
            }
          }
        }
      }

      .friend-thanks-title {
        color: var(--red);
        position: relative;

        .fa-address-card {
          color: var(--green7);
          font-size: 24px;
          margin-right: 5px;
        }
      }

      .friend-title {
        color: var(--darkBlue);
        position: relative;

        .fa-chain {
          color: var(--green7);
          font-size: 30px;
          margin-right: 5px;
        }
      }

      hr {
        position: relative;
        margin: 40px auto;
        border: 2px dashed var(--blue2);
        overflow: visible;

        &:before {
          position: absolute;
          top: -21px;
          left: 5%;
          color: var(--red);
          content: "\e673";
          font-size: 40px;
          line-height: 1;
          transition: all 1s ease-in-out;
          font-family: iconfont;
        }

        &:hover:before {
          left: calc(95% - 20px);
        }
      }

      .form-wrap {
        margin: 0 auto;
        overflow: hidden;
        width: 530px;
        height: 447px;
        position: relative;
        top: 0;
        transition: all 1s ease-in-out 0.3s;
        z-index: 0;

        .before-img {
          position: absolute;
          bottom: 126px;
          left: 0;
          border: 1px solid rgb(207 160 172 / 50%);
          border-radius: 24px 24px 12px 12px;
          background:
            radial-gradient(circle at 15% 15%, rgb(255 255 255 / 80%), transparent 28%),
            linear-gradient(145deg, #fffaf7, #f3dce2 58%, #dbe8f1);
          width: 100%;
          height: 317px;
          z-index: -100;
          pointer-events: none;
          box-shadow: 0 18px 42px rgb(103 75 83 / 12%);
        }

        .after-img {
          position: absolute;
          bottom: -2px;
          left: 0;
          display: grid;
          place-items: end center;
          padding-bottom: 30px;
          color: #a56e7b;
          font-family: Georgia, serif;
          font-size: 32px;
          background:
            linear-gradient(145deg, transparent 49%, rgb(243 210 218 / 96%) 50%) left / 50% 100% no-repeat,
            linear-gradient(215deg, transparent 49%, rgb(225 235 243 / 97%) 50%) right / 50% 100% no-repeat,
            linear-gradient(180deg, transparent 0 20%, #f7e6e9 21%);
          border-radius: 0 0 24px 24px;
          width: 530px;
          height: 259px;
          z-index: 100;
          width: 100%;
          pointer-events: none;
          filter: drop-shadow(0 16px 18px rgb(103 75 83 / 14%));
        }

        .envelope {
          position: relative;
          margin: 0 auto;
          transition: all 1s ease-in-out 0.3s;
          padding: 200px 20px 20px;

          .form-main {
            background: linear-gradient(160deg, #fffdfa, #f6e6ea);
            margin: 0 auto;
            border-radius: 10px;
            overflow: hidden;
            transition: all 0.3s ease;
            border: 1px solid rgb(207 163 173 / 48%);

            .envelope-img {
              width: 100%;
              height: 190px;
              object-fit: cover;
              object-position: center 20%;
              filter: saturate(0.82) brightness(1.04);
            }

            &:hover {
              border-color: var(--gray4);
            }

            .envelope-content {
              h3 {
                text-align: center;
              }

              .envelope-content-form {
                .form-friend {
                  padding: 20px 0;

                  .user-title {
                    text-align: right;
                    user-select: none;
                    color: #755f66;

                    div {
                      height: 55px;
                      line-height: 55px;
                      text-align: center;
                    }
                  }

                  .user-content {
                    text-align: left;

                    .friend-url-tip {
                      color: var(--bigRed1);
                      font-size: 14px;
                    }

                    > div {
                      height: 55px;
                      display: flex;
                      align-items: center;

                      &:first-child {
                        margin-top: 20px;
                      }
                    }

                    :deep(.el-input__wrapper) {
                      border: none;
                      height: 35px;
                      background: var(--whiteMask);
                    }
                  }
                }

                .submit-button-wrap {
                  margin-top: 5px;
                }
              }

              .envelope-footer {
                .envelope-footer-img {
                  width: 100%;
                  margin: 5px auto;
                }
              }

              .envelope-footer-text {
                font-size: 12px;
                text-align: center;
                color: var(--bigRed1);
              }
            }
          }
        }
      }

      :deep(.recommendFriend) {
        .card-item {
          &::before {
            line-height: 62px;
            content: "推荐";
            position: absolute;
            z-index: 10;
            color: var(--white);
            top: -15px;
            letter-spacing: 3px;
            left: 15px;
            font-size: 15px;
            width: 44px;
            height: 50px;
            display: flex;
            justify-content: center;
            background: linear-gradient(90deg, var(--orange), var(--orange6));
            border-radius: 0px 0px 12px 12px;
          }
        }
      }
    }
  }
}

@media screen and (max-width: 700px) {
  .friend-container {
    .friend-wrap {
      .friend-main {
        .friend-apply-section {
          padding: 20px 16px;

          .friend-form-tip {
            padding: 16px;
          }

          .self-card-section {
            .self-card-header {
              align-items: flex-start;
              flex-direction: column;

              p {
                text-align: left;
              }
            }

            .self-card {
              padding: 18px 14px;

              .self-card-main {
                align-items: flex-start;
                flex-direction: column;
              }

              .self-card-list {
                .self-card-item {
                  grid-template-columns: 1fr;
                }
              }
            }
          }
        }

        .form-wrap {
          width: auto;
        }
      }
    }
  }
}

@media screen and (max-width: 500px) {
  .friend-container {
    .friend-wrap {
      padding: 0 10px;

      .friend-main {
        padding: 40px 15px;
      }
    }
  }
}

.friend-application-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  align-items: start;
  gap: clamp(24px, 4vw, 56px);
  margin-top: 34px;
}

.friend-info-column,
.friend-envelope-column {
  min-width: 0;
}

.friend-envelope-column {
  position: relative;
  padding-top: 4px;
  width: min(530px, 100%);
  justify-self: center;
}

.matched-envelope {
  position: relative;
  width: 100%;
  border: 0;
  padding: 0;
  color: #405247;
  background: transparent;
}

.closed-envelope {
  cursor: pointer;
  transition: transform .25s ease, filter .25s ease;

  &:hover {
    transform: translateY(-7px);
    filter: drop-shadow(0 20px 28px rgb(65 99 75 / 18%));
  }

  img { display: block; width: 100%; border-radius: 25px; }

  span {
    position: absolute;
    left: 50%;
    bottom: 9%;
    transform: translateX(-50%);
    white-space: nowrap;
    padding: 8px 16px;
    border-radius: 999px;
    color: #49604f;
    background: rgb(255 253 247 / 82%);
    box-shadow: 0 8px 20px rgb(65 99 75 / 10%);
    font-family: "STKaiti", "KaiTi", serif;
  }
}

.open-envelope {
  aspect-ratio: 4 / 3;
  min-height: 0;
  overflow: hidden;
  border-radius: 25px;
  background: #fffdf7;
  box-shadow: 0 22px 55px rgb(65 99 75 / 16%);

  .open-envelope-art {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .close-letter {
    position: absolute;
    z-index: 4;
    top: 18px;
    right: 18px;
    width: 34px;
    height: 34px;
    border: 1px solid rgb(120 151 123 / 42%);
    border-radius: 50%;
    color: #506a57;
    background: rgb(255 253 247 / 86%);
    cursor: pointer;
    font-size: 22px;
  }

  .envelope-content {
    position: absolute;
    z-index: 2;
    top: 19%;
    left: 15%;
    width: 70%;
    margin: 0;
    padding: 0;
    box-sizing: border-box;
  }

  .letter-heading {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    margin-bottom: 8px;
  }

  .letter-heading span {
    color: #a4826b;
    font-size: 9px;
    font-weight: 800;
    letter-spacing: .18em;
  }

  .envelope-content h3 {
    margin: 0;
    color: #405247;
    font-family: "STKaiti", "KaiTi", serif;
    font-size: 22px;
  }
}

.friend-letter-form { display: grid; gap: 6px; }
.letter-field { display: grid; grid-template-columns: 68px minmax(0, 1fr); align-items: center; gap: 8px; color: #52675a; font-size: 12px; font-weight: 700; }
.letter-field-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
.letter-field-grid .letter-field { display: block; }
.letter-field-grid .letter-field > span { display: block; margin-bottom: 3px; }
.letter-field :deep(.el-input__wrapper) { min-height: 30px; padding: 0 9px; border-radius: 7px; background: rgb(255 254 249 / 86%); box-shadow: 0 0 0 1px rgb(129 153 125 / 32%) inset; }
.letter-field :deep(.el-input__inner) { height: 30px; color: #415447; font-size: 12px; }
.letter-submit-row { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin-top: 2px; }
.letter-submit-row small { color: #7f8e82; font-size: 9px; line-height: 1.4; }
.letter-submit { flex: 0 0 auto; height: 30px; padding: 0 15px; border: 1px solid #829f84; border-radius: 999px; color: #fff; background: linear-gradient(135deg, #8ca98d, #668169); box-shadow: 0 6px 15px rgb(65 99 75 / 14%); cursor: pointer; font-size: 12px; font-weight: 800; }
.letter-submit:hover { transform: translateY(-1px); filter: brightness(1.05); }

@media (max-width: 920px) {
  .friend-application-grid { grid-template-columns: 1fr; }
  .friend-envelope-column { width: min(620px, 100%); margin: 0 auto; }
}

@media (max-width: 560px) {
  .friend-form-heading h2 {
    max-width: 100%;
    font-size: 22px;
    line-height: 1.45;
    overflow-wrap: anywhere;
  }
  .friend-apply-section { padding-inline: 16px !important; }
  .open-envelope { aspect-ratio: auto; min-height: 560px; background: #fffdf7; }
  .open-envelope .open-envelope-art { height: 280px; object-fit: cover; }
  .open-envelope .envelope-content { top: 84px; left: 8%; width: 84%; }
  .open-envelope .letter-heading { margin-bottom: 12px; }
  .open-envelope .envelope-content h3 { font-size: 20px; }
  .friend-letter-form { gap: 9px; }
  .letter-field { grid-template-columns: 64px minmax(0, 1fr); }
  .letter-field-grid { grid-template-columns: 1fr; gap: 8px; }
  .letter-field-grid .letter-field { display: grid; }
  .letter-field-grid .letter-field > span { margin: 0; }
  .letter-submit-row { align-items: flex-end; margin-top: 4px; }
  .closed-envelope span { font-size: 13px; }
}
</style>

<style scoped lang="scss">
/* v14：信纸与信封同宽，并通过前后两层形成抽信动画。 */
.friend-container .matched-envelope.open-envelope {
  --letter-side: 4%;
  overflow: visible;
  border-color: transparent;
  background: transparent;
  box-shadow: none;
}

.friend-container .open-envelope::before {
  display: none;
}

.friend-container .open-envelope .envelope-content {
  top: 16px;
  left: var(--letter-side);
  z-index: 2;
  box-sizing: border-box;
  width: calc(100% - var(--letter-side) * 2);
  padding: 16px 4% 12px;
  overflow: hidden;
  border: 1px solid rgb(123 151 119 / 36%);
  border-radius: 19px 19px 5px 5px;
  background:
    repeating-linear-gradient(0deg, rgb(126 153 122 / 8%) 0 1px, transparent 1px 31px),
    linear-gradient(180deg, #fffef8, #fcfbef);
  box-shadow: 0 14px 32px rgb(62 85 65 / 13%);
  transform-origin: center bottom;
  animation: friend-letter-rise 0.72s cubic-bezier(0.2, 0.78, 0.25, 1) both;
}

.friend-container .open-envelope .open-envelope-art,
.friend-container .open-envelope .open-envelope-front {
  position: absolute;
  left: var(--letter-side);
  bottom: -7%;
  box-sizing: border-box;
  width: calc(100% - var(--letter-side) * 2);
  height: 38%;
  object-fit: cover;
  object-position: center bottom;
  border-radius: 0 0 22px 22px;
  pointer-events: none;
}

.friend-container .open-envelope .open-envelope-art {
  z-index: 1;
  opacity: 0.84;
  animation: friend-envelope-settle 0.58s ease-out both;
}

.friend-container .open-envelope .open-envelope-front {
  z-index: 3;
  opacity: 1;
  clip-path: inset(48% 0 0 0);
  filter: saturate(0.9);
  animation: friend-envelope-settle 0.58s ease-out both;
}

.friend-container .open-envelope .close-letter {
  z-index: 7;
  top: -13px;
  right: -13px;
  width: 39px;
  height: 39px;
  box-shadow: 0 8px 20px rgb(65 99 75 / 14%);
  transition: transform 0.2s ease, background-color 0.2s ease;
}

.friend-container .open-envelope .close-letter:hover {
  background: #fffdf7;
  transform: rotate(7deg) scale(1.06);
}

.friend-container .open-envelope .friend-mahiru-strip {
  position: relative;
  z-index: 1;
  width: 100%;
  margin-top: 7px;
}

.friend-container .open-envelope .status-jump-after-strip {
  position: relative;
  z-index: 4;
}

@keyframes friend-letter-rise {
  from {
    opacity: 0.55;
    transform: translateY(185px) scale(0.965);
  }
  62% {
    opacity: 1;
  }
  to {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
}

@keyframes friend-envelope-settle {
  from {
    opacity: 0;
    transform: translateY(18px) scale(0.985);
  }
  to {
    transform: translateY(0) scale(1);
  }
}

@media (prefers-reduced-motion: reduce) {
  .friend-container .open-envelope .envelope-content,
  .friend-container .open-envelope .open-envelope-art,
  .friend-container .open-envelope .open-envelope-front {
    animation: none;
  }
}

@media (max-width: 560px) {
  .friend-container .matched-envelope.open-envelope {
    --letter-side: 3%;
  }

  .friend-container .open-envelope .envelope-content {
    top: 14px;
    left: var(--letter-side);
    width: calc(100% - var(--letter-side) * 2);
    padding: 13px 4% 10px;
  }

  .friend-container .open-envelope .close-letter {
    top: -10px;
    right: -9px;
    width: 36px;
    height: 36px;
  }
}
</style>

<style scoped lang="scss">
/* v12：参考双栏说明 + 单栏申请表，压缩首屏占用并保留真昼信封。 */
.friend-container .friend-wrap .friend-main {
  max-width: 1280px;
  padding: clamp(22px, 3vw, 38px);
}

.friend-container .friend-wrap .friend-main .friend-apply-section {
  padding: clamp(22px, 3vw, 34px);
}

.friend-overview-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.05fr) minmax(320px, 0.95fr);
  gap: 22px;
  margin: 24px 0 30px;
}

.friend-overview-grid > section {
  box-sizing: border-box;
  min-width: 0;
  margin: 0 !important;
  padding: 22px !important;
  border: 1px solid rgb(120 151 123 / 32%) !important;
  border-radius: 22px !important;
  background: rgb(255 254 249 / 82%) !important;
  box-shadow: 0 12px 28px rgb(65 99 75 / 8%) !important;
}

.compact-panel-title {
  display: flex;
  align-items: center;
  gap: 9px;
  margin-bottom: 15px;
  color: #405348;

  span {
    color: #e6a9af;
    font-size: 21px;
  }

  h3 {
    margin: 0;
    font-size: 19px;
  }
}

.friend-container .friend-overview-grid .self-card {
  min-height: 0 !important;
  height: auto !important;
  flex-basis: auto !important;
  padding: 17px !important;
  border-radius: 16px !important;
  background: linear-gradient(145deg, #f1f7ed, #fbfcf7) !important;
  box-shadow: none !important;
}

.friend-container .friend-overview-grid .self-card::after {
  width: 38px;
  height: 38px;
  top: 15px;
  right: 15px;
  border-radius: 13px;
}

.friend-container .friend-overview-grid .self-card-main {
  gap: 14px;
  margin-bottom: 13px;
  padding-bottom: 13px;
}

.friend-container .friend-overview-grid .self-card-avatar {
  width: 62px;
  height: 62px;
  border-radius: 18px;
}

.friend-container .friend-overview-grid .self-card-intro {
  min-width: 0;

  h2 {
    margin-bottom: 4px;
    font-size: 20px;
  }

  p {
    font-size: 12px;
    line-height: 1.55;
  }
}

.friend-container .friend-overview-grid .self-card-list {
  gap: 7px;
}

.friend-container .friend-overview-grid .self-card-item {
  grid-template-columns: 44px minmax(0, 1fr) 52px;
  gap: 8px;
  min-height: 38px;
  padding: 6px 9px;
  border-radius: 11px;

  .item-label,
  .item-value {
    font-size: 11px;
    line-height: 1.45;
  }

  .item-value {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .item-button {
    height: 27px;
    font-size: 11px;
  }
}

.friend-container .friend-overview-grid .self-card-actions {
  gap: 8px;
  margin-top: 12px;
  padding-top: 0;

  .card-action {
    padding: 8px 14px;
    font-size: 11px;
  }
}

.friend-container .friend-overview-grid .friend-form-tip {
  color: #526259;
  line-height: 1.75;
}

.exchange-note {
  padding: 16px 18px;
  border-left: 3px solid #80a485;
  border-radius: 0 14px 14px 0;
  background: linear-gradient(135deg, rgb(233 243 228 / 76%), rgb(255 248 248 / 84%));

  p {
    margin: 0;
    font-size: 13px;
  }

  p + p {
    margin-top: 8px;
  }
}

.exchange-illustration {
  position: relative;
  overflow: hidden;
  width: 100%;
  height: clamp(220px, 20vw, 300px);
  margin: 16px 0 0;
  border: 1px solid rgb(120 151 123 / 30%);
  border-radius: 16px;
  background: #eef4e9;
  box-shadow: 0 12px 24px rgb(65 99 75 / 10%);

  &::after {
    position: absolute;
    inset: 0;
    content: "";
    pointer-events: none;
    box-shadow: inset 0 0 0 1px rgb(255 255 255 / 42%);
  }

  img {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
    object-position: center 49%;
    transition: transform 0.45s ease;
  }
}

.friend-form-tip:hover .exchange-illustration img {
  transform: scale(1.025);
}

.friend-container .friend-envelope-column {
  width: min(1040px, 100%);
  margin: 0 auto;
}

.friend-container .envelope-column-header {
  min-height: 0;
  margin: 0 0 15px;
  padding: 0 4px;

  h3 {
    margin: 10px 0 0;
    color: #405348;
    font-size: 20px;
  }
}

.friend-container .matched-envelope {
  width: 100%;
  border-radius: 22px;
}

.friend-container .closed-envelope {
  width: min(560px, 100%);
  min-height: 340px !important;
  height: 340px !important;
  flex-basis: 340px !important;
  margin: 0 auto;

  img {
    width: 86%;
    max-height: 82%;
  }
}

.friend-container .matched-envelope.open-envelope {
  min-height: 680px !important;
  height: 680px !important;
  flex-basis: 680px !important;
}

.friend-container .open-envelope::before {
  inset: 18px 3% 64px;
}

.friend-container .open-envelope .envelope-content {
  top: 28px;
  left: 8%;
  width: 84%;
}

.friend-container .open-envelope .letter-heading {
  margin-bottom: 14px;
}

.friend-container .open-envelope .letter-heading h3 {
  font-size: 25px;
}

.friend-container .friend-letter-form {
  gap: 10px;
}

.friend-container .letter-field-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.friend-container .letter-field,
.friend-container .letter-field-grid .letter-field {
  grid-template-columns: 56px minmax(0, 1fr);
  gap: 8px;
  font-size: 12px;
}

.friend-container .letter-field :deep(.el-input__wrapper) {
  min-height: 36px;
}

.friend-container .letter-field :deep(.el-input__inner) {
  height: 34px;
  font-size: 12px;
}

.friend-container .letter-submit-row {
  margin-top: 4px;
  gap: 7px;
}

.friend-container .open-envelope .friend-mahiru-strip {
  position: static;
  display: block;
  width: 100%;
  height: 54px;
  margin: 8px auto 0;
  object-fit: contain;
  mix-blend-mode: multiply;
}

.friend-container .status-jump-after-strip {
  margin-top: 0;
}

.friend-container .open-envelope .open-envelope-art {
  left: 4%;
  bottom: -8%;
  width: 92%;
  height: 37%;
  opacity: 0.78;
}

.friend-container .application-status-panel {
  width: min(1040px, 100%);
  margin: 22px auto 0;
  padding: 16px 18px;
}

@media (max-width: 820px) {
  .friend-overview-grid {
    grid-template-columns: 1fr;
  }

  .friend-container .envelope-column-header {
    align-items: flex-start;
    flex-direction: column;
  }

  .friend-container .envelope-column-header p {
    text-align: left;
  }
}

@media (max-width: 560px) {
  .friend-container .friend-wrap .friend-main,
  .friend-container .friend-wrap .friend-main .friend-apply-section {
    padding: 16px;
  }

  .friend-overview-grid {
    gap: 14px;
    margin-block: 18px 22px;
  }

  .friend-overview-grid > section {
    padding: 16px !important;
  }

  .exchange-illustration {
    height: 190px;
  }

  .friend-container .friend-overview-grid .self-card-item {
    grid-template-columns: 38px minmax(0, 1fr) 46px;
  }

  .friend-container .closed-envelope {
    min-height: 260px !important;
    height: 260px !important;
    flex-basis: 260px !important;
  }

  .friend-container .matched-envelope.open-envelope {
    min-height: 690px !important;
    height: 690px !important;
    flex-basis: 690px !important;
  }

  .friend-container .open-envelope .envelope-content {
    top: 26px;
    left: 6%;
    width: 88%;
  }

  .friend-container .letter-field-grid {
    grid-template-columns: 1fr;
    gap: 9px;
  }

  .friend-container .open-envelope .friend-mahiru-strip {
    height: 44px;
  }
}
</style>

<style scoped lang="scss">
/* v16：使用 important 抵御旧主题尾部级联，三层左右边缘必须完全一致。 */
.friend-container .open-envelope .envelope-content,
.friend-container .open-envelope .open-envelope-art,
.friend-container .open-envelope .open-envelope-front {
  left: 4% !important;
  width: 92% !important;
}

@media (max-width: 560px) {
  .friend-container .open-envelope .envelope-content,
  .friend-container .open-envelope .open-envelope-art,
  .friend-container .open-envelope .open-envelope-front {
    left: 3% !important;
    width: 94% !important;
  }
}
</style>

<style scoped lang="scss">
/* v15-final：覆盖旧版遗留宽度，锁定信纸与信封的同一条边界。 */
.friend-container .matched-envelope.open-envelope {
  --letter-side: 4%;
  overflow: visible;
  border-color: transparent;
  background: transparent;
  box-shadow: none;
}

.friend-container .open-envelope .envelope-content {
  top: 16px;
  left: var(--letter-side);
  width: calc(100% - var(--letter-side) * 2);
  padding: 16px 4% 12px;
}

.friend-container .open-envelope .open-envelope-art,
.friend-container .open-envelope .open-envelope-front {
  left: var(--letter-side);
  bottom: -7%;
  width: calc(100% - var(--letter-side) * 2);
  height: 38%;
}

@media (max-width: 560px) {
  .friend-container .matched-envelope.open-envelope {
    --letter-side: 3%;
  }

  .friend-container .open-envelope .envelope-content {
    top: 14px;
    left: var(--letter-side);
    width: calc(100% - var(--letter-side) * 2);
    padding: 13px 4% 10px;
  }
}
</style>

<style scoped lang="scss">
/* v10：按参考图恢复上下排布与窄高信封比例。 */
.friend-container .friend-application-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 44px;
}

.friend-container .friend-info-column {
  width: min(920px, 100%);
  margin-inline: auto;
}

.friend-container .friend-info-column .self-card-section {
  margin-bottom: 0;
}

.friend-container .self-card {
  min-height: 520px;
  height: auto;
  flex-basis: auto;
}

.friend-container .friend-envelope-column {
  width: min(620px, 100%);
  margin-inline: auto;
}

.friend-container .matched-envelope,
.friend-container .open-envelope {
  min-height: 960px;
  height: 960px;
  flex-basis: 960px;
  border-radius: 24px;
}

.friend-container .closed-envelope {
  min-height: 620px;
  height: 620px;
  flex-basis: 620px;
}

.friend-container .open-envelope::before {
  inset: 20px 5% 68px;
}

.friend-container .open-envelope .envelope-content {
  top: 34px;
  left: 8.5%;
  width: 83%;
}

.friend-container .letter-character-banner {
  display: block;
  width: 100%;
  height: 238px;
  margin: 0 0 28px;
  border: 1px solid rgb(119 151 121 / 34%);
  border-radius: 14px 14px 4px 4px;
  object-fit: cover;
  object-position: center 34%;
  box-shadow: 0 10px 24px rgb(57 83 62 / 11%);
}

.friend-container .open-envelope .letter-heading {
  margin-bottom: 28px;
}

.friend-container .open-envelope .letter-heading h3 {
  font-size: 29px;
}

.friend-container .friend-letter-form {
  gap: 14px;
}

.friend-container .letter-field,
.friend-container .letter-field-grid .letter-field {
  grid-template-columns: 70px minmax(0, 1fr);
}

.friend-container .letter-field :deep(.el-input__wrapper) {
  min-height: 41px;
}

.friend-container .letter-field :deep(.el-input__inner) {
  height: 39px;
}

.friend-container .open-envelope .open-envelope-art {
  left: 5%;
  bottom: -7%;
  width: 90%;
  height: 39%;
}

.friend-container .open-envelope .friend-mahiru-strip {
  left: 6.5%;
  bottom: 184px;
  width: 87%;
  height: 62px;
}

.friend-container .application-status-panel {
  width: min(920px, 100%);
  box-sizing: border-box;
  margin: 36px auto 0;
}

@media (max-width: 700px) {
  .friend-container .friend-application-grid { gap: 30px; }
  .friend-container .self-card { min-height: 0; height: auto; }
  .friend-container .matched-envelope,
  .friend-container .open-envelope { min-height: 830px; height: 830px; flex-basis: 830px; }
  .friend-container .closed-envelope { min-height: 500px; height: 500px; flex-basis: 500px; }
  .friend-container .letter-character-banner { height: 176px; margin-bottom: 20px; }
  .friend-container .open-envelope .envelope-content { top: 28px; left: 7%; width: 86%; }
  .friend-container .open-envelope .letter-heading { margin-bottom: 18px; }
  .friend-container .friend-letter-form { gap: 10px; }
  .friend-container .open-envelope .open-envelope-art { bottom: -5%; height: 34%; }
  .friend-container .open-envelope .friend-mahiru-strip { bottom: 135px; height: 48px; }
}

@media (max-width: 430px) {
  .friend-container .matched-envelope,
  .friend-container .open-envelope { min-height: 785px; height: 785px; flex-basis: 785px; }
  .friend-container .letter-character-banner { height: 145px; }
  .friend-container .letter-field,
  .friend-container .letter-field-grid .letter-field { grid-template-columns: 58px minmax(0, 1fr); }
  .friend-container .open-envelope .letter-heading h3 { font-size: 24px; }
  .friend-container .open-envelope .letter-heading p { font-size: 10px; }
  .friend-container .open-envelope .friend-mahiru-strip { bottom: 118px; height: 42px; }
}
</style>

<style scoped lang="scss">
/* v11：透明横条进入表单内容流，并延长信纸以消除拥挤。 */
.friend-container .matched-envelope,
.friend-container .open-envelope {
  min-height: 1100px;
  height: 1100px;
  flex-basis: 1100px;
}

.friend-container .open-envelope .envelope-content {
  top: 34px;
}

.friend-container .open-envelope .letter-heading {
  margin-bottom: 34px;
}

.friend-container .friend-letter-form {
  gap: 18px;
}

.friend-container .letter-submit-row {
  margin-top: 14px;
  gap: 10px;
}

.friend-container .open-envelope .friend-mahiru-strip {
  position: static;
  left: auto;
  bottom: auto;
  display: block;
  width: 100%;
  height: 64px;
  margin: 18px auto 0;
  object-fit: contain;
  opacity: 1;
  filter: drop-shadow(0 5px 10px rgb(65 99 75 / 8%));
}

.friend-container .open-envelope .open-envelope-art {
  bottom: -4%;
  height: 34%;
}

@media (max-width: 700px) {
  .friend-container .matched-envelope,
  .friend-container .open-envelope { min-height: 950px; height: 950px; flex-basis: 950px; }
  .friend-container .friend-letter-form { gap: 13px; }
  .friend-container .open-envelope .friend-mahiru-strip { height: 52px; margin-top: 14px; }
  .friend-container .open-envelope .open-envelope-art { bottom: -3%; height: 31%; }
}

@media (max-width: 430px) {
  .friend-container .matched-envelope,
  .friend-container .open-envelope { min-height: 910px; height: 910px; flex-basis: 910px; }
  .friend-container .open-envelope .letter-heading { margin-bottom: 22px; }
  .friend-container .friend-letter-form { gap: 12px; }
  .friend-container .letter-submit-row { margin-top: 10px; }
  .friend-container .open-envelope .friend-mahiru-strip { height: 46px; margin-top: 12px; }
}
</style>

<style scoped lang="scss">
/* 最终尺寸锁定：避免旧主题兼容样式覆盖新版等高信笺。 */
.friend-container .self-card,
.friend-container .matched-envelope {
  box-sizing: border-box;
  min-height: 720px;
  height: 720px;
  flex-basis: 720px;
}
.friend-container .self-card {
  padding: 34px !important;
  border-color: rgb(110 146 116 / 55%) !important;
  background: radial-gradient(circle at 88% 8%, rgb(226 180 189 / 20%), transparent 25%), linear-gradient(145deg, #edf5e8, #fbfdf7 52%, #dcebd9) !important;
}
@media (max-width: 560px) {
  .friend-container .self-card,
  .friend-container .matched-envelope { min-height: 650px; height: 650px; flex-basis: 650px; }
}
</style>

<style scoped lang="scss">
/* v9：信纸、生成信封与真昼条带保持同宽，移除表单顶部插画。 */
.friend-container .open-envelope {
  --envelope-side: 5%;
}

.friend-container .open-envelope::before {
  inset: 22px var(--envelope-side) 72px;
  border-radius: 18px 18px 12px 12px;
}

.friend-container .open-envelope .open-envelope-art {
  left: var(--envelope-side);
  right: auto;
  bottom: -13%;
  width: calc(100% - var(--envelope-side) * 2);
  height: 45%;
  object-fit: cover;
  object-position: center bottom;
}

.friend-container .open-envelope .envelope-content {
  top: 64px;
  left: 9%;
  width: 82%;
}

.friend-container .open-envelope .letter-heading {
  margin-bottom: 24px;
}

.friend-container .open-envelope .letter-heading h3 {
  font-size: 29px;
}

.friend-container .friend-letter-form {
  gap: 13px;
}

.friend-container .letter-submit-row {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  margin-top: 8px;
  text-align: center;
}

.friend-container .letter-submit {
  min-width: 112px;
  margin-inline: auto;
}

.friend-container .status-jump {
  padding: 2px 8px;
  border: 0;
  color: #68806d;
  background: transparent;
  font: 700 12px/1.4 "STKaiti", "KaiTi", serif;
  text-decoration: underline;
  text-decoration-style: wavy;
  text-underline-offset: 4px;
  cursor: pointer;
}

.friend-container .open-envelope .friend-mahiru-strip {
  position: absolute;
  z-index: 6;
  left: var(--envelope-side);
  bottom: 126px;
  display: block;
  width: calc(100% - var(--envelope-side) * 2);
  height: 58px;
  margin: 0;
  object-fit: contain;
  opacity: 1;
  filter: drop-shadow(0 5px 10px rgb(65 99 75 / 9%));
  pointer-events: none;
}

.friend-container .application-status-panel {
  scroll-margin-top: 110px;
  margin: 30px 0 0;
  border-color: rgb(110 146 116 / 42%);
  background:
    radial-gradient(circle at 96% 8%, rgb(226 180 189 / 18%), transparent 24%),
    linear-gradient(135deg, #f8fbf4, #e6f0e2);
}

.friend-container .status-panel-head > div small {
  display: block;
  margin-top: 5px;
  color: #7d8d81;
  font-size: 12px;
}

.friend-container .status-login-prompt {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 18px;
  margin-top: 18px;
  padding: 14px 16px;
  border: 1px dashed rgb(110 146 116 / 42%);
  border-radius: 12px;
  color: #66776b;
  background: rgb(255 253 247 / 68%);
  font-size: 13px;
}

.friend-container .status-login-prompt button {
  flex: none;
  padding: 8px 16px;
  border: 1px solid #78977b;
  border-radius: 999px;
  color: #fff;
  background: #78977b;
  cursor: pointer;
}

@media (max-width: 560px) {
  .friend-container .open-envelope .envelope-content { top: 46px; left: 8%; width: 84%; }
  .friend-container .open-envelope .letter-heading { margin-bottom: 16px; }
  .friend-container .open-envelope .letter-heading h3 { font-size: 25px; }
  .friend-container .friend-letter-form { gap: 9px; }
  .friend-container .open-envelope .friend-mahiru-strip { bottom: 100px; height: 42px; }
  .friend-container .status-login-prompt { align-items: flex-start; flex-direction: column; }
}
</style>

<style scoped lang="scss">
/* v8：参考用户给出的纵向信封表单，表单与信封合成一个完整主体。 */
.friend-container .friend-wrap .friend-main .friend-apply-section {
  --friend-sage: #6f9274;
  --friend-sage-dark: #405c48;
  --friend-paper: #fffdf4;
}

.friend-container .friend-application-grid {
  grid-template-columns: minmax(0, .92fr) minmax(470px, 1.08fr);
  gap: clamp(34px, 4vw, 64px);
  align-items: stretch;
}

.friend-container .self-card,
.friend-container .matched-envelope {
  box-sizing: border-box;
  min-height: 720px;
  height: 720px;
  flex-basis: 720px;
}

.friend-container .self-card {
  justify-content: space-between;
  padding: 34px !important;
  border-color: rgb(110 146 116 / 55%) !important;
  background:
    radial-gradient(circle at 88% 8%, rgb(226 180 189 / 20%), transparent 25%),
    linear-gradient(145deg, #edf5e8, #fbfdf7 52%, #dcebd9) !important;
}

.friend-container .self-card-list {
  display: grid;
  align-content: center;
  gap: 14px;
}

.friend-container .friend-envelope-column {
  min-width: 0;
}

.friend-container .matched-envelope {
  position: relative;
  width: 100%;
  overflow: hidden;
  border: 1px solid rgb(110 146 116 / 52%);
  border-radius: 26px;
  box-shadow: 0 22px 50px rgb(53 78 59 / 16%);
}

.friend-container .closed-envelope {
  background: linear-gradient(145deg, #eef5e8, #fffdf4 48%, #cddfc9);
}

.friend-container .open-envelope {
  padding: 0;
  background:
    radial-gradient(circle at 50% 0, rgb(255 255 255 / 72%), transparent 38%),
    linear-gradient(155deg, #e2eddc, #f8f8eb 48%, #c9ddc4);
}

.friend-container .open-envelope::before {
  inset: 22px 22px 94px;
  z-index: 1;
  border: 1px solid rgb(123 151 119 / 38%);
  border-radius: 20px;
  background:
    repeating-linear-gradient(0deg, rgb(117 145 112 / 7%) 0 1px, transparent 1px 27px),
    linear-gradient(180deg, rgb(255 253 244 / 98%), rgb(249 248 235 / 96%));
  box-shadow: 0 14px 30px rgb(61 79 58 / 12%), inset 0 0 0 7px rgb(255 255 255 / 46%);
}

.friend-container .open-envelope .open-envelope-art {
  z-index: 2;
  inset: auto -2% -17%;
  width: 104%;
  height: 41%;
  object-fit: cover;
  object-position: center bottom;
  opacity: .96;
  filter: saturate(.68) hue-rotate(20deg) brightness(1.06);
  pointer-events: none;
}

.friend-container .open-envelope .envelope-content {
  z-index: 3;
  top: 38px;
  left: 10%;
  width: 80%;
}

.friend-container .letter-character-banner {
  display: block;
  width: 100%;
  height: 132px;
  margin-bottom: 16px;
  border: 1px solid rgb(123 151 119 / 35%);
  border-radius: 14px 14px 5px 5px;
  object-fit: cover;
  object-position: center 33%;
  box-shadow: 0 8px 20px rgb(62 85 65 / 10%);
}

.friend-container .open-envelope .letter-heading {
  display: block !important;
  margin: 0 0 14px;
  text-align: center;
}

.friend-container .open-envelope .letter-heading h3 {
  margin: 0;
  color: var(--friend-sage-dark);
  font: 700 24px/1.25 "STKaiti", "KaiTi", serif;
  letter-spacing: .08em;
}

.friend-container .open-envelope .letter-heading p {
  margin: 6px 0 0;
  color: #849087;
  font-size: 11px;
}

.friend-container .friend-letter-form {
  display: grid;
  gap: 10px;
}

.friend-container .letter-field-grid {
  display: contents;
}

.friend-container .letter-field,
.friend-container .letter-field-grid .letter-field {
  display: grid;
  grid-template-columns: 62px minmax(0, 1fr);
  align-items: center;
  gap: 10px;
  margin: 0;
  color: #506357;
  font: 700 14px/1.3 "STKaiti", "KaiTi", serif;
}

.friend-container .letter-field-grid .letter-field > span {
  display: block;
  margin: 0;
}

.friend-container .letter-field :deep(.el-input__wrapper) {
  min-height: 37px;
  padding: 0 12px;
  border: 1px solid rgb(124 151 120 / 34%);
  border-radius: 8px;
  background: rgb(255 255 250 / 82%);
  box-shadow: inset 0 1px 2px rgb(64 84 65 / 5%);
}

.friend-container .letter-field :deep(.el-input__wrapper.is-focus) {
  border-color: #7d9f80;
  box-shadow: 0 0 0 3px rgb(125 159 128 / 12%);
}

.friend-container .letter-field :deep(.el-input__inner) {
  height: 35px;
  color: #3f5145;
  font-size: 13px;
}

.friend-container .letter-submit-row {
  display: grid;
  justify-items: center;
  gap: 9px;
  margin-top: 4px;
}

.friend-container .letter-submit-row small {
  max-width: none;
  color: #78877d;
  font-size: 10px;
}

.friend-container .letter-submit {
  height: 36px;
  padding: 0 24px;
  border: 1px solid #67876c;
  border-radius: 8px;
  color: #fffdf7;
  background: linear-gradient(135deg, #8dac91, #627f68);
  box-shadow: 0 8px 18px rgb(74 105 79 / 17%);
}

.friend-container .letter-welcome {
  margin-top: 12px;
  color: #657b69;
  text-align: center;
  font: 700 12px/1.2 "STKaiti", "KaiTi", serif;
  letter-spacing: .16em;
}

.friend-container .close-letter {
  z-index: 8;
  top: 14px;
  right: 14px;
}

.friend-container .friend-mahiru-strip {
  position: relative;
  z-index: 4;
  width: min(1160px, 98%);
  height: 92px;
  margin-top: 34px;
}

@media (max-width: 1020px) {
  .friend-container .friend-application-grid { grid-template-columns: 1fr; }
  .friend-container .friend-info-column,
  .friend-container .friend-envelope-column { width: min(660px, 100%); margin-inline: auto; }
}

@media (max-width: 560px) {
  .friend-container .self-card,
  .friend-container .matched-envelope { min-height: 650px; height: 650px; flex-basis: 650px; }
  .friend-container .open-envelope::before { inset: 14px 10px 78px; }
  .friend-container .open-envelope .envelope-content { top: 28px; left: 7%; width: 86%; }
  .friend-container .letter-character-banner { height: 108px; }
  .friend-container .open-envelope .open-envelope-art { bottom: -10%; height: 32%; }
  .friend-container .friend-mahiru-strip { height: 58px; }
}
</style>

<style scoped lang="scss">
/* 本站信息与申请信笺采用同一套绿色等高版式。 */
.friend-application-grid {
  align-items: stretch;
  gap: clamp(28px, 3.5vw, 48px);
}

.friend-info-column,
.friend-envelope-column {
  display: flex;
  flex-direction: column;
  width: 100%;
}

.self-card-section {
  display: flex;
  flex: 1;
  flex-direction: column;
}

.self-card-header,
.envelope-column-header {
  min-height: 58px;
  margin-bottom: 14px;
}

.envelope-column-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 18px;
}

.envelope-column-header p {
  margin: 0;
  color: #708278;
  font-size: 13px;
  line-height: 1.65;
  text-align: right;
}

.friend-container .self-card {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 548px;
  border: 1px solid #a9c2a5 !important;
  background:
    radial-gradient(circle at 92% 8%, rgb(231 190 196 / 20%), transparent 24%),
    linear-gradient(145deg, #edf5e8 0%, #f8fbf3 48%, #e4efe0 100%) !important;
  box-shadow: 0 18px 42px rgb(65 99 75 / 12%) !important;
}

.friend-container .self-card-main {
  padding-bottom: 22px;
  border-bottom-color: #bfd0ba !important;
}

.friend-container .self-card-list { flex: 1; }

.friend-container .self-card-item {
  border-color: #bfd3bb !important;
  background: rgb(248 252 244 / 88%) !important;
}

.friend-container .self-card-item:hover {
  border-color: #85a483 !important;
  background: #fffdf7 !important;
}

.friend-envelope-column { width: 100%; padding-top: 0; }

.matched-envelope {
  flex: 0 0 548px;
  box-sizing: border-box;
  height: 548px;
  min-height: 548px;
  border: 1px solid #a9c2a5;
  border-radius: 24px;
}

.closed-envelope {
  display: grid;
  place-items: center;
  overflow: hidden;
  background:
    radial-gradient(circle at 18% 18%, rgb(255 253 247 / 82%), transparent 25%),
    linear-gradient(150deg, #dfead9, #f5f5e7 58%, #c9dcc4);
  box-shadow: 0 18px 42px rgb(65 99 75 / 12%);
}

.closed-envelope img {
  width: 92%;
  max-height: 88%;
  border-radius: 20px;
  object-fit: contain;
  filter: drop-shadow(0 16px 24px rgb(65 77 57 / 16%));
}

.closed-envelope span { bottom: 5%; }

.open-envelope {
  aspect-ratio: auto;
  min-height: 548px;
  overflow: hidden;
  background:
    repeating-linear-gradient(0deg, rgb(126 153 122 / 7%) 0 1px, transparent 1px 28px),
    linear-gradient(160deg, #fffdf7, #f2f5e9);
  box-shadow: 0 18px 42px rgb(65 99 75 / 12%);
}

.open-envelope::before {
  content: "";
  position: absolute;
  inset: 24px 24px 112px;
  border: 1px solid rgb(148 174 143 / 34%);
  border-radius: 16px 16px 5px 5px;
  box-shadow: inset 0 0 0 6px rgb(255 255 255 / 48%);
  pointer-events: none;
}

.open-envelope .open-envelope-art {
  inset: auto 0 -25%;
  height: 62%;
  object-fit: cover;
  object-position: center bottom;
  opacity: .94;
  filter: saturate(.82) hue-rotate(18deg);
}

.open-envelope .envelope-content {
  top: 44px;
  left: 10%;
  width: 80%;
}

.open-envelope .letter-heading { margin-bottom: 20px; }
.open-envelope .envelope-content h3 { font-size: 26px; }
.friend-letter-form { gap: 13px; }
.letter-field { grid-template-columns: 82px minmax(0, 1fr); gap: 11px; font-size: 13px; }
.letter-field-grid { gap: 14px; }
.letter-field :deep(.el-input__wrapper) { min-height: 38px; border-radius: 10px; background: rgb(255 254 249 / 94%); }
.letter-field :deep(.el-input__inner) { height: 38px; font-size: 13px; }
.letter-submit-row { margin-top: 8px; }
.letter-submit-row small { max-width: 70%; font-size: 10px; }
.letter-submit { height: 36px; padding-inline: 20px; }

.friend-mahiru-strip {
  display: block;
  width: min(1120px, 96%);
  height: 88px;
  margin: 30px auto 2px;
  object-fit: contain;
  opacity: .96;
  filter: drop-shadow(0 8px 16px rgb(65 99 75 / 9%));
}

@media (max-width: 920px) {
  .friend-container .self-card,
  .matched-envelope { min-height: 520px; }
  .matched-envelope { flex-basis: 520px; height: 520px; }
}

@media (max-width: 560px) {
  .self-card-header,
  .envelope-column-header { min-height: 0; }
  .envelope-column-header { align-items: flex-start; flex-direction: column; }
  .envelope-column-header p { text-align: left; }
  .open-envelope { flex-basis: 625px; height: 625px; min-height: 625px; }
  .open-envelope::before { inset: 18px 12px 100px; }
  .open-envelope .open-envelope-art { bottom: -13%; height: 48%; }
  .open-envelope .envelope-content { top: 54px; left: 8%; width: 84%; }
  .letter-field-grid { grid-template-columns: 1fr; }
  .friend-mahiru-strip { height: 62px; width: 100%; }
}
</style>

<style scoped lang="scss">
.application-status-panel {
  margin: 26px 0;
  padding: 20px 22px;
  border: 1px solid rgb(120 151 123 / 34%);
  border-radius: 18px;
  background: linear-gradient(135deg, rgb(255 253 248 / 96%), rgb(234 242 229 / 94%));
  .status-panel-head { display:flex; align-items:center; justify-content:space-between; h3{margin:0;color:#405348;} button{border:0;background:transparent;color:#78977b;font-weight:700;} }
  .application-list { display:grid; gap:10px; margin-top:16px; }
  .application-row { display:grid; grid-template-columns:1fr auto; gap:8px 14px; padding:13px 15px; border-radius:12px; background:rgb(255 255 255 / 66%); div{min-width:0;} strong,small{display:block;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;} small{margin-top:4px;color:#89958c;} p{grid-column:1/-1;margin:0;color:#a1535c;font-size:13px;} }
  .status-empty { margin:16px 0 0;color:#839086;font-size:13px; }
}
</style>

<style lang="scss" scoped>
.friend-container {
  .friend-head {
    background-position: center 38%;

    h1 {
      color: #405247;
      text-shadow: 0 2px 12px rgb(255 253 247 / 88%);
    }
  }

  .friend-wrap .friend-main {
    .friend-apply-section {
      border-color: rgb(120 151 123 / 48%);
      background:
        radial-gradient(circle at 0% 0%, rgb(223 234 222 / 70%), transparent 28%),
        linear-gradient(145deg, rgb(255 253 247 / 96%), rgb(241 247 236 / 94%));
      box-shadow: 0 20px 45px rgb(65 99 75 / 11%);
    }

    .friend-form-badge,
    .self-card-badge {
      color: #41634b;
      border-color: rgb(120 151 123 / 52%);
      background: #e2ecdc;
    }

    .friend-form-tip,
    .self-card,
    .self-card-item {
      border-color: rgb(120 151 123 / 44%);
      background: rgb(248 251 244 / 92%);
      box-shadow: 0 12px 28px rgb(65 99 75 / 9%);
    }

    .item-button,
    .card-action.primary-action {
      border-color: #78977b;
      color: #fffdf7;
      background: linear-gradient(135deg, #8daa8e, #68856b);
    }

    .card-action.secondary-action {
      color: #41634b;
      border-color: #8faa90;
      background: #f6faF2;
    }

    .form-wrap {
      .before-img {
        background:
          linear-gradient(145deg, transparent 49%, rgb(183 205 176 / 96%) 50%) left / 50% 100% no-repeat,
          linear-gradient(215deg, transparent 49%, rgb(221 234 216 / 97%) 50%) right / 50% 100% no-repeat,
          linear-gradient(180deg, transparent 0 20%, #e6efe1 21%);
      }

      .after-img {
        background: linear-gradient(145deg, #f9f8ec, #cfdfc8 58%, #aac2a8);
        border-color: rgb(120 151 123 / 52%);

        span { color: #68856b; }
      }

      .envelope .form-main {
        background: linear-gradient(160deg, #fffdf7, #edf4e9);
        border-color: rgb(120 151 123 / 48%);

        .user-title { color: #405247; }
      }
    }
  }

  .friend-wrap {
    padding-top: 40px;
    background: var(--background);

    .friend-main {
      margin-top: 0;
    }
  }
}
</style>

<style scoped lang="scss">
/* 新版友链信笺最终覆盖层。 */
.friend-container .self-card,
.friend-container .matched-envelope {
  box-sizing: border-box;
  min-height: 720px;
  height: 720px;
  flex-basis: 720px;
}
.friend-container .self-card {
  padding: 34px !important;
  border-color: rgb(110 146 116 / 55%) !important;
  background: radial-gradient(circle at 88% 8%, rgb(226 180 189 / 20%), transparent 25%), linear-gradient(145deg, #edf5e8, #fbfdf7 52%, #dcebd9) !important;
}
@media (max-width: 560px) {
  .friend-container .self-card,
  .friend-container .matched-envelope { min-height: 650px; height: 650px; flex-basis: 650px; }
}
</style>

<style scoped lang="scss">
/* v10-final：上下结构和参考图纵向比例的最终级联锁定。 */
.friend-container .friend-application-grid { grid-template-columns: minmax(0, 1fr); gap: 44px; }
.friend-container .friend-info-column { width: min(920px, 100%); margin-inline: auto; }
.friend-container .self-card { min-height: 520px; height: auto; flex-basis: auto; }
.friend-container .friend-envelope-column { width: min(620px, 100%); margin-inline: auto; }
.friend-container .matched-envelope,
.friend-container .open-envelope { min-height: 960px; height: 960px; flex-basis: 960px; }
.friend-container .closed-envelope { min-height: 620px; height: 620px; flex-basis: 620px; }
.friend-container .open-envelope::before { inset: 20px 5% 68px; }
.friend-container .open-envelope .envelope-content { top: 34px; left: 8.5%; width: 83%; }
.friend-container .letter-character-banner {
  display: block;
  width: 100%;
  height: 238px;
  margin: 0 0 28px;
  border: 1px solid rgb(119 151 121 / 34%);
  border-radius: 14px 14px 4px 4px;
  object-fit: cover;
  object-position: center 34%;
  box-shadow: 0 10px 24px rgb(57 83 62 / 11%);
}
.friend-container .open-envelope .letter-heading { margin-bottom: 28px; }
.friend-container .open-envelope .letter-heading h3 { font-size: 29px; }
.friend-container .friend-letter-form { gap: 14px; }
.friend-container .letter-field,
.friend-container .letter-field-grid .letter-field { grid-template-columns: 70px minmax(0, 1fr); }
.friend-container .letter-field :deep(.el-input__wrapper) { min-height: 41px; }
.friend-container .letter-field :deep(.el-input__inner) { height: 39px; }
.friend-container .open-envelope .open-envelope-art { left: 5%; bottom: -7%; width: 90%; height: 39%; }
.friend-container .open-envelope .friend-mahiru-strip { left: 6.5%; bottom: 184px; width: 87%; height: 62px; }
.friend-container .application-status-panel { width: min(920px, 100%); box-sizing: border-box; margin: 36px auto 0; }

@media (max-width: 700px) {
  .friend-container .friend-application-grid { gap: 30px; }
  .friend-container .self-card { min-height: 0; height: auto; }
  .friend-container .matched-envelope,
  .friend-container .open-envelope { min-height: 830px; height: 830px; flex-basis: 830px; }
  .friend-container .closed-envelope { min-height: 500px; height: 500px; flex-basis: 500px; }
  .friend-container .letter-character-banner { height: 176px; margin-bottom: 20px; }
  .friend-container .open-envelope .envelope-content { top: 28px; left: 7%; width: 86%; }
  .friend-container .open-envelope .letter-heading { margin-bottom: 18px; }
  .friend-container .friend-letter-form { gap: 10px; }
  .friend-container .open-envelope .open-envelope-art { bottom: -5%; height: 34%; }
  .friend-container .open-envelope .friend-mahiru-strip { bottom: 135px; height: 48px; }
}

@media (max-width: 430px) {
  .friend-container .matched-envelope,
  .friend-container .open-envelope { min-height: 785px; height: 785px; flex-basis: 785px; }
  .friend-container .letter-character-banner { height: 145px; }
  .friend-container .letter-field,
  .friend-container .letter-field-grid .letter-field { grid-template-columns: 58px minmax(0, 1fr); }
  .friend-container .open-envelope .letter-heading h3 { font-size: 24px; }
  .friend-container .open-envelope .letter-heading p { font-size: 10px; }
  .friend-container .open-envelope .friend-mahiru-strip { bottom: 118px; height: 42px; }
}
</style>

<style scoped lang="scss">
/* v11-final：透明横条与加长信纸的最终级联锁定。 */
.friend-container .matched-envelope,
.friend-container .open-envelope { min-height: 1160px; height: 1160px; flex-basis: 1160px; }
.friend-container .open-envelope .letter-heading { margin-bottom: 38px; }
.friend-container .friend-letter-form { gap: 20px; }
.friend-container .letter-submit-row { margin-top: 18px; gap: 12px; }
.friend-container .open-envelope .friend-mahiru-strip {
  position: static;
  left: auto;
  bottom: auto;
  display: block;
  width: 100%;
  height: 64px;
  margin: 14px auto 0;
  background: transparent !important;
  object-fit: contain;
  opacity: 1;
  mix-blend-mode: multiply;
  filter: drop-shadow(0 5px 10px rgb(65 99 75 / 8%));
}
.friend-container .status-jump-after-strip {
  display: block;
  width: max-content;
  margin: 2px auto 0;
}
.friend-container .open-envelope .open-envelope-art { bottom: -3%; height: 32%; }

@media (max-width: 700px) {
  .friend-container .matched-envelope,
  .friend-container .open-envelope { min-height: 990px; height: 990px; flex-basis: 990px; }
  .friend-container .friend-letter-form { gap: 14px; }
  .friend-container .open-envelope .friend-mahiru-strip { height: 52px; margin-top: 12px; }
  .friend-container .open-envelope .open-envelope-art { bottom: -2%; height: 30%; }
}
@media (max-width: 430px) {
  .friend-container .matched-envelope,
  .friend-container .open-envelope { min-height: 950px; height: 950px; flex-basis: 950px; }
  .friend-container .open-envelope .letter-heading { margin-bottom: 22px; }
  .friend-container .friend-letter-form { gap: 12px; }
  .friend-container .letter-submit-row { margin-top: 10px; }
  .friend-container .open-envelope .friend-mahiru-strip { height: 46px; margin-top: 10px; }
}
</style>

<style scoped lang="scss">
/* v13：紧凑版最终尺寸，必须位于历史兼容样式之后。 */
.friend-container .friend-overview-grid .self-card {
  min-height: 0 !important;
  height: auto !important;
  flex-basis: auto !important;
  padding: 17px !important;
}

.friend-container .closed-envelope {
  min-height: 340px !important;
  height: 340px !important;
  flex-basis: 340px !important;
}

.friend-container .matched-envelope.open-envelope {
  min-height: 680px !important;
  height: 680px !important;
  flex-basis: 680px !important;
}

.friend-container .open-envelope .envelope-content {
  top: 28px;
  left: 8%;
  width: 84%;
}

.friend-container .open-envelope .letter-heading {
  margin-bottom: 14px;
}

.friend-container .friend-letter-form {
  gap: 10px;
}

.friend-container .letter-submit-row {
  margin-top: 4px;
  gap: 7px;
}

.friend-container .open-envelope .friend-mahiru-strip {
  height: 54px;
  margin-top: 8px;
}

.friend-container .open-envelope .open-envelope-art {
  left: 4%;
  bottom: -8%;
  width: 92%;
  height: 37%;
}

@media (max-width: 560px) {
  .friend-container .friend-overview-grid .self-card-main {
    flex-direction: row !important;
    align-items: center !important;
    gap: 11px !important;
    text-align: left !important;
  }

  .friend-container .friend-overview-grid .self-card-avatar {
    width: 56px !important;
    height: 56px !important;
    border-radius: 16px !important;
  }

  .friend-container .friend-overview-grid .self-card-intro h2 {
    margin-bottom: 3px !important;
    font-size: 18px !important;
  }

  .friend-container .friend-overview-grid .self-card-intro p {
    font-size: 11px !important;
    line-height: 1.45 !important;
  }

  .friend-container .friend-overview-grid .self-card-item {
    display: grid !important;
    grid-template-columns: 36px minmax(0, 1fr) 42px !important;
    gap: 6px !important;
    min-height: 34px !important;
    padding: 6px 7px !important;
  }

  .friend-container .friend-overview-grid .self-card-item .item-label,
  .friend-container .friend-overview-grid .self-card-item .item-value {
    margin: 0 !important;
    font-size: 10px !important;
  }

  .friend-container .friend-overview-grid .self-card-item .item-button {
    width: auto !important;
    height: 25px !important;
    margin: 0 !important;
    padding: 0 5px !important;
    font-size: 10px !important;
  }

  .friend-container .friend-overview-grid .self-card-actions {
    flex-direction: row !important;
    align-items: center !important;
  }

  .friend-container .friend-overview-grid .self-card-actions .card-action {
    width: auto !important;
    margin: 0 !important;
    padding: 7px 10px !important;
  }

  .friend-container .closed-envelope {
    min-height: 260px !important;
    height: 260px !important;
    flex-basis: 260px !important;
  }

  .friend-container .matched-envelope.open-envelope {
    min-height: 690px !important;
    height: 690px !important;
    flex-basis: 690px !important;
  }

  .friend-container .open-envelope .envelope-content {
    top: 26px;
    left: 6%;
    width: 88%;
  }

  .friend-container .open-envelope .friend-mahiru-strip {
    height: 44px;
  }
}
</style>
