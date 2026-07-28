<template>
  <div class="my-header myBetween">
    <div class="logo">博客后台管理</div>
    <div class="header-right">
      <div class="admin-index" @click="router.push({ path: '/' })">
        <img class="admin-index-icon" :src="frontIcon" alt="" />
        <span>&nbsp;去往前台</span>
      </div>
      <button
        type="button"
        class="admin-sakura-toggle"
        :class="{ active: sakuraEnabled }"
        :title="sakuraEnabled ? '关闭后台樱花特效' : '开启后台樱花特效'"
        @click="toggleSakura"
      >
        <img :src="sakuraIcon" alt="" />
        <span>{{ sakuraEnabled ? "樱花开启" : "樱花关闭" }}</span>
      </button>
      <div class="header-user-avatar">
        <el-dropdown popper-class="user-avatar-dropdown" placement="bottom">
          <el-avatar class="user-avatar" :size="40" :src="currentAdmin.avatar" />
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item @click="logout()">退出</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
    </div>
  </div>
</template>
<script setup lang="ts">
import { notifySuccess } from "@/utils/notify";
import { useStore } from "@/stores";
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import type { CurrentAdmin } from "@/types/user";
import frontIcon from "@/assets/theme/mahiru/nav-article.png";
import sakuraIcon from "@/assets/theme/mahiru/v2/tool-sakura.png";

const store = useStore();
const router = useRouter();

const currentAdmin = computed(() => store.currentAdmin ?? ({} as CurrentAdmin));
const sakuraEnabled = ref(localStorage.getItem("admin-sakura-enabled") !== "false");

const toggleSakura = (): void => {
  sakuraEnabled.value = !sakuraEnabled.value;
  localStorage.setItem("admin-sakura-enabled", String(sakuraEnabled.value));
  if (sakuraEnabled.value) {
    window.startSakura?.();
    notifySuccess("后台樱花特效已开启");
  } else {
    window.stopSakura?.();
    notifySuccess("后台樱花特效已关闭");
  }
};

onMounted(() => {
  if (sakuraEnabled.value) window.startSakura?.();
  else window.stopSakura?.();
});

const logout = (): void => {
  notifySuccess("退出登录成功！");
  store.loadCurrentAdmin(null);
  router.push({ path: "/" });
};
</script>
<style lang="scss" scoped>
.my-header {
  position: fixed;
  left: 0;
  top: 0;
  z-index: 50;
  width: 100%;
  height: 70px;
  color: #405247;
  background: rgb(255 253 247 / 92%);
  border-bottom: 1px solid rgb(120 151 123 / 28%);
  box-shadow: 0 8px 28px rgb(65 99 75 / 8%);
  backdrop-filter: blur(16px);

  .logo {
    line-height: 70px;
    margin-left: 70px;
    font-size: 22px;
    font-family: "STKaiti", "KaiTi", serif;
    font-weight: 700;
    letter-spacing: 2px;
  }

  .header-right {
    display: flex;
    justify-content: flex-end;
    margin-right: 40px;

    .admin-index {
      height: 40px;
      line-height: 40px;
      font-size: 15px;
      margin-right: 20px;
      padding: 0 14px 0 8px;
      border: 1px solid rgb(120 151 123 / 34%);
      border-radius: 999px;
      background: #edf4e9;
      cursor: pointer;

      .admin-index-icon {
        width: 32px;
        height: 32px;
        vertical-align: -11px;
        margin-right: 2px;
      }
    }

    .admin-sakura-toggle {
      display: flex;
      align-items: center;
      gap: 5px;
      height: 40px;
      margin-right: 16px;
      padding: 0 13px 0 7px;
      border: 1px solid rgb(120 151 123 / 34%);
      border-radius: 999px;
      color: #607567;
      background: #f4f7ef;
      cursor: pointer;
      transition: transform .2s ease, box-shadow .2s ease, background .2s ease;

      img { width: 31px; height: 31px; object-fit: contain; filter: grayscale(.55); }
      span { font-size: 13px; font-weight: 700; }
      &.active { background: #e3eedf; box-shadow: 0 7px 18px rgb(65 99 75 / 11%); }
      &.active img { filter: none; animation: sakura-turn 5s linear infinite; }
      &:hover { transform: translateY(-2px); }
    }

    .header-user-avatar {
      display: flex;
      align-items: center;
    }
  }
}

@keyframes sakura-turn { to { transform: rotate(360deg); } }

@media (max-width: 720px) {
  .my-header .header-right {
    margin-right: 14px;
    .admin-sakura-toggle span,
    .admin-index span { display: none; }
    .admin-sakura-toggle,
    .admin-index { width: 42px; padding: 0; justify-content: center; }
  }
}
</style>
