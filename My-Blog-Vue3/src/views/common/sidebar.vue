<template>
  <div class="sidebar">
    <el-menu
      class="sidebar-el-menu"
      :default-active="route.path"
    background-color="transparent"
    text-color="#405247"
    active-text-color="#41634b"
      unique-opened
      router
    >
      <el-menu-item v-for="item in items" :index="item.index" :key="item.index">
        <el-icon>
          <component :is="item.icon" />
        </el-icon>
        {{ item.title }}
      </el-menu-item>
    </el-menu>
  </div>
</template>
<script setup lang="ts">
import { ref, onMounted, computed } from "vue";
import { useRoute } from "vue-router";
import { useStore } from "@/stores";
import type { CurrentAdmin } from "@/types/user";

const route = useRoute();
const store = useStore();

const currentAdmin = computed(() => store.currentAdmin ?? ({} as CurrentAdmin));

interface MenuItem {
  icon: string;
  index: string;
  title: string;
}

const items = ref<MenuItem[]>([
  {
    icon: "HomeFilled",
    index: "/backendMain",
    title: "系统首页",
  },
  {
    icon: "Tools",
    index: "/webEdit",
    title: "网站设置",
  },
  {
    icon: "UserFilled",
    index: "/userList",
    title: "用户管理",
  },
  {
    icon: "Postcard",
    index: "/postList",
    title: "文章管理",
  },
  {
    icon: "Notebook",
    index: "/sortList",
    title: "分类管理",
  },
  {
    icon: "ChatRound",
    index: "/weiYanList",
    title: "微言管理",
  },
  {
    icon: "CircleCheck",
    index: "/progressList",
    title: "文章进展管理",
  },
  {
    icon: "Edit",
    index: "/commentList",
    title: "评论管理",
  },
  {
    icon: "Comment",
    index: "/treeHoleList",
    title: "留言墙管理",
  },
  {
    icon: "Paperclip",
    index: "/resourceList",
    title: "七牛云资源管理",
  },
  {
    icon: "PictureRounded",
    index: "/resourcePathList",
    title: "友链审核与资源",
  },
  {
    icon: "CameraFilled",
    index: "/momentList",
    title: "说说管理",
  },
  {
    icon: "Failed",
    index: "/prohibitedWordsList",
    title: "违禁词管理",
  },
]);

onMounted(() => {
  if (currentAdmin.value.userType === 3) {
    items.value = items.value.filter((item) => item.index !== "/userList");
  }
});
</script>
<style lang="scss" scoped>
.sidebar {
  display: block;
  position: absolute;
  left: 0;
  top: 70px;
  bottom: 0;
  overflow-y: scroll;
  z-index: 20;
  background: rgb(255 253 247 / 94%);
  border-right: 1px solid rgb(120 151 123 / 26%);
  box-shadow: 8px 0 26px rgb(65 99 75 / 7%);

  &::-webkit-scrollbar {
    width: 0;
  }

  &-el-menu {
    width: 200px;
    border-right: 0;

    :deep(.el-menu-item) {
      height: 48px;
      margin: 5px 10px;
      border-radius: 12px;
      transition: 180ms ease;

      &:hover {
        color: #41634b;
        background: #edf4e9;
      }

      &.is-active {
        font-weight: 700;
        background: linear-gradient(135deg, #dce9d7, #f8f4e8);
        box-shadow: 0 7px 18px rgb(65 99 75 / 9%);
      }
    }
  }

  > ul {
    height: 100%;
  }
}

@media screen and (max-width: 820px) {
  .sidebar-el-menu { width: 72px; }
  .sidebar :deep(.el-menu-item) {
    justify-content: center;
    padding: 0 !important;
    font-size: 0;

    .el-icon { margin: 0; font-size: 20px; }
  }
}
</style>
