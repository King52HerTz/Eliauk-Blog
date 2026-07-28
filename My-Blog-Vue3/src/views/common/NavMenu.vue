<template>
  <!-- 常规头部导航列表 -->
  <template v-if="!isMobile">
    <div class="center-toolbar screen-none">
      <ul class="scroll-menu">
        <!-- 文章 -->
        <li>
          <el-popover
            transition="el-zoom-in-center"
            :hide-after="300"
            popper-class="mk-popper"
            placement="bottom"
            trigger="hover"
          >
            <div class="mk-popover_item myBetween">
              <!-- 分类 -->
              <li @click="router.push({ path: '/sort' })">
                <img class="sub-art" :src="subCategoryIcon" alt="" />
                分类
              </li>
              <!-- 标签 -->
              <li @click="router.push({ path: '/tags', query: { labelId: 25 } })">
                <img class="sub-art" :src="subTagIcon" alt="" />
                标签
              </li>
            </div>
            <template #reference>
              <span class="menu-item-link">
                <img class="nav-art" :src="navArticleIcon" alt="" />
                文章
              </span>
            </template>
          </el-popover>
        </li>
        <!-- 空间 -->
        <li>
          <el-popover
            transition="el-zoom-in-center"
            :hide-after="300"
            popper-class="mk-popper"
            placement="bottom"
            trigger="hover"
          >
            <div class="mk-popover_item myBetween">
              <!-- 音乐 -->
              <li @click="router.push({ path: '/funny' })">
                <img class="sub-art" :src="subMusicIcon" alt="" />
                音乐厅
              </li>
              <!-- 藏宝阁 -->
              <li @click="router.push({ path: '/tools' })">
                <img class="sub-art" :src="subTreasureIcon" alt="" />
                百宝箱
              </li>
            </div>
            <template #reference>
              <span class="menu-item-link">
                <img class="nav-art" :src="navSpaceIcon" alt="" />
                空间
              </span>
            </template>
          </el-popover>
        </li>
        <!-- 我的 -->
        <li>
          <el-popover
            transition="el-zoom-in-center"
            :hide-after="300"
            popper-class="mk-popper"
            placement="bottom"
            trigger="hover"
          >
            <div class="mk-popover_item myBetween">
              <!-- 相册 -->
              <li @click="router.push({ path: '/travel' })"><img class="sub-art" :src="subAlbumIcon" alt="" /> <span>相册</span></li>
              <li @click="router.push({ path: '/moments' })"><img class="sub-art" :src="momentsIcon" alt="" /> <span>说说</span></li>
              <!-- 关于 -->
              <li @click="router.push({ path: '/about' })"><img class="sub-art" :src="subAboutIcon" alt="" /> <span>关于我</span></li>
            </div>
            <template #reference>
              <span class="menu-item-link">
                <img class="nav-art" :src="navMineIcon" alt="" />
                我的
              </span>
            </template>
          </el-popover>
        </li>
        <!-- 社交 -->
        <li>
          <el-popover
            transition="el-zoom-in-center"
            :hide-after="300"
            popper-class="mk-popper"
            placement="bottom"
            trigger="hover"
          >
            <div class="mk-popover_item myBetween">
              <!-- 友链 -->
              <li @click="router.push({ path: '/friend' })"><img class="sub-art" :src="subFriendIcon" alt="" /> <span>友链</span></li>
              <!-- 留言墙 -->
              <li @click="router.push({ path: '/message' })"><img class="sub-art" :src="subMessageIcon" alt="" /> <span>留言墙</span></li>
            </div>
            <template #reference>
              <span class="menu-item-link">
                <img class="nav-art" :src="navSocialIcon" alt="" />
                社交
              </span>
            </template>
          </el-popover>
        </li>
      </ul>
    </div>
    <div class="center-toolbar">
      <ul class="scroll-menu">
        <!-- 随机文章 -->
        <li
          class="menu-tool-item waifu-relocated-tool"
          title="随便看看-随机访问一篇本站文章"
          @click="emit('openRandomArticle')"
        >
          <div class="icon-container"><img class="tool-art" :src="toolRandomIcon" alt="" /></div>
        </li>
        <!-- 切换背景 -->
        <li
          class="menu-tool-item waifu-relocated-tool"
          title="切换背景-换一种背景，换一种感觉。"
          id="changeThemeRef"
          @click="emit('openChangeBg')"
        >
          <div class="icon-container"><img class="tool-art" :src="toolBackgroundIcon" alt="" /></div>
        </li>
        <!-- 关闭樱花 -->
        <li class="menu-tool-item waifu-relocated-tool" title="切换樱花飘落效果" aria-label="切换樱花飘落效果" @click="emit('handleSakura')">
          <div class="icon-container">
            <img class="tool-art" :src="toolSakuraIcon" alt="" />
          </div>
        </li>
        <!-- 后台管理 -->
        <li class="menu-tool-item waifu-relocated-tool" title="进入后台管理" @click="openAdmin">
          <div class="icon-container"><img class="tool-art" :src="toolAdminIcon" alt="" /></div>
        </li>
        <!-- 关灯 -->
        <li class="menu-tool-item icon-container change-color-icon">
          <switchBtn id="changeColorRef" @click="emit('changeColor')" />
        </li>
        <!-- 个人中心 -->
        <li class="user-center">
          <el-dropdown placement="bottom" popper-class="user-center-dropdown">
            <el-avatar
              class="user-avatar"
              :size="36"
              :src="currentUser?.avatar ? currentUser.avatar : webInfo.avatar"
            />
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item
                  @click="router.push({ path: '/user' })"
                  v-if="currentUser"
                  class="user"
                >
                  <i class="fa fa-user-circle" aria-hidden="true"></i>
                  <span>个人</span>
                </el-dropdown-item>
                <el-dropdown-item @click="emit('logout')" v-if="currentUser" class="logout">
                  <i class="fa fa-sign-out" aria-hidden="true"></i>
                  <span>退出</span>
                </el-dropdown-item>
                <el-dropdown-item
                  @click="router.push({ path: '/user' })"
                  v-if="!currentUser"
                  class="login"
                >
                  <i class="fa fa-sign-in" aria-hidden="true"></i>
                  <span>登录</span>
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </li>
      </ul>
    </div>
  </template>
</template>

<script setup lang="ts">
import { defineAsyncComponent, computed } from "vue";
import { useRouter } from "vue-router";
import { useStore } from "@/stores";
import type { WebInfo } from "@/types";
import navArticleIcon from "@/assets/theme/mahiru/nav-article.png";
import navSpaceIcon from "@/assets/theme/mahiru/nav-space.png";
import navMineIcon from "@/assets/theme/mahiru/nav-mine.png";
import navSocialIcon from "@/assets/theme/mahiru/nav-social.png";
import subCategoryIcon from "@/assets/theme/mahiru/v2/sub-category.png";
import subTagIcon from "@/assets/theme/mahiru/v2/sub-tag.png";
import subMusicIcon from "@/assets/theme/mahiru/v2/sub-music-hall.png";
import subTreasureIcon from "@/assets/theme/mahiru/v2/sub-treasure.png";
import subAlbumIcon from "@/assets/theme/mahiru/v2/sub-album.png";
import subAboutIcon from "@/assets/theme/mahiru/v2/sub-about.png";
import momentsIcon from "@/assets/theme/mahiru/v3/moments-icon.webp";
import subFriendIcon from "@/assets/theme/mahiru/v2/sub-friend.png";
import subMessageIcon from "@/assets/theme/mahiru/v2/sub-message.png";
import toolRandomIcon from "@/assets/theme/mahiru/v2/tool-random.png";
import toolBackgroundIcon from "@/assets/theme/mahiru/v2/tool-background.png";
import toolSakuraIcon from "@/assets/theme/mahiru/v2/tool-sakura.png";
import toolAdminIcon from "@/assets/theme/mahiru/v2/tool-admin.png";

const router = useRouter();
const store = useStore();

const currentUser = computed(() => store.currentUser);
const webInfo = computed<WebInfo>(() => store.webInfo);

const switchBtn = defineAsyncComponent(() => import("./switchBtn.vue"));

interface Props {
  isMobile?: boolean;
}

withDefaults(defineProps<Props>(), {
  isMobile: false,
});

interface Emits {
  openPcGame: [];
  edit: [];
  openRandomArticle: [];
  openChangeBg: [];
  handleSakura: [];
  changeColor: [];
  logout: [];
}

const emit = defineEmits<Emits>();

const openAdmin = async (): Promise<void> => {
  const { notifySuccess } = await import("@/utils/notify");
  notifySuccess(store.currentAdmin?.accessToken ? "正在返回管理后台…" : "正在打开后台登录室…");
  await router.push(store.currentAdmin?.accessToken ? "/backendMain" : "/verifyLogin");
};
</script>

<style lang="scss" scoped>
.center-toolbar {
  .scroll-menu {
    color: var(--red1);
    display: flex;
    justify-content: flex-end;
    padding: 0;

    > li {
      list-style: none;
      margin-right: 24px;
      font-size: 17px;
      height: 50px;
      line-height: 50px;
      position: relative;
      text-decoration: none;
      background: var(--gradientAnimation);
      background-size: 0px 3px;
      transition: background-size 800ms;

      .menu-item-link {
        display: flex;
        align-items: center;
        gap: 7px;
        cursor: pointer;

        .nav-art {
          width: 31px;
          height: 31px;
          object-fit: contain;
          filter: drop-shadow(0 3px 6px rgb(65 99 75 / 13%));
          transition: transform 240ms ease;
        }

        img {
          vertical-align: -3px;
        }
      }

      &.menu-tool-item {
        color: var(--fontColor);
        font-size: 20px;

        &.change-color-icon {
          transform: scale(0.16);
          width: 70px;
          height: 0;
        }

        .tool-art {
          display: block;
          width: 31px;
          height: 31px;
          object-fit: contain;
          filter: drop-shadow(0 3px 7px rgb(65 99 75 / 13%));
          transition: transform 220ms ease;
        }
      }

      &:hover {
        color: var(--orange2);
        background-position-x: left;
        background-size: 100% 3px;

        .nav-art {
          transform: translateY(-2px) rotate(-3deg);
        }

        .tool-art {
          transform: translateY(-2px) rotate(4deg);
        }
      }

      &:last-child {
        margin-right: 0;
        display: flex;
        align-items: center;
      }
    }
  }
}

.waifu-relocated-tool {
  display: none !important;
}

// 媒体查询
@media screen and (max-width: 950px) {
  .screen-none {
    display: none;
  }
}
</style>

<style lang="scss">
// 顶部工具栏下拉内容
.mk-popper {
  .mk-popover_item {
    li {
      list-style: none;
      padding: 8px;
      font-size: 16px;
      color: var(--red);

      img {
        vertical-align: -3px;
      }

      .sub-art {
        width: 28px;
        height: 28px;
        margin-right: 5px;
        object-fit: contain;
        vertical-align: -8px;
        filter: drop-shadow(0 2px 5px rgb(65 99 75 / 12%));
      }

      &:hover {
        background: var(--red);
        color: var(--white);
        padding: 8px;
        border-radius: 100px;
        animation: slide-top 0.5s ease-in-out both;
      }
    }
  }
}

.user-center-dropdown {
  font-size: unset !important;
  color: unset !important;
  background: unset !important;
  padding: unset !important;

  .el-dropdown-menu {
    align-items: center;
    border-radius: 13px;
    padding: 6px;
    border: 0;
    background: var(--blue);

    .el-dropdown-menu__item {
      font-size: unset;
      line-height: 26px;
      padding: 10px;
      color: var(--red);

      &:hover {
        border-radius: 8px;
        animation: slide-top 0.5s ease-in-out both;
        background-color: var(--red);
        color: var(--white);
      }

      &.user,
      &.login,
      &.logout {
        &:hover {
          color: var(--white);
        }
      }
    }

    &.active {
      display: flex;
    }
  }
}
</style>
