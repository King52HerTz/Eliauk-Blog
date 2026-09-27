<template>
  <div class="content transformCenter">
    <div class="left">
      <img :src="loginArt" class="admin-login-art" alt="真昼主题后台登录插画" />
      <div class="login-art-copy">
        <strong>春日管理室</strong>
        <span>认真整理每一篇文章，也照看每一张留言。</span>
      </div>
    </div>
    <div class="right">
      <div class="top">
        <div class="top-item">
          <span class="top-text" @click="router.push({ path: '/' })">首页</span>
        </div>
        <div class="top-item">
          <span class="top-text" @click="router.push({ path: '/user' })">前台用户登录</span>
        </div>
      </div>
      <div class="form-wrapper transformCenter">
        <h1>Eliauk 's Blog</h1>
        <p class="form-subtitle">请输入管理员账号，进入内容管理空间。</p>
        <input type="text" class="inputs user" v-model="account" placeholder="请输入账号" />
        <div class="password-field">
          <input
            :type="showPassword ? 'text' : 'password'"
            class="inputs pwd"
            v-model="password"
            @keyup.enter="login()"
            placeholder="请输入密码"
          />
          <button type="button" class="password-toggle" :aria-label="showPassword ? '隐藏密码' : '显示密码'" @click="showPassword = !showPassword">
            <el-icon aria-hidden="true"><Hide v-if="showPassword" /><View v-else /></el-icon>
          </button>
        </div>
        <proButton
          :info="'提交'"
          @click="login()"
          :before="$constant?.before_color_1"
          :after="$constant?.after_color_1"
        />
      </div>
    </div>
  </div>
</template>
<script setup lang="ts">
import api from "@/api";
import { ref, type Ref } from "vue";
import { defineAsyncComponent, type Component } from "vue";
import { useRouter } from "vue-router";
import { useStore } from "@/stores";
import { useGlobalProperties } from "@/composables/useGlobalProperties";
import { useFormValidation } from "@/composables/useFormValidation";
import type { CurrentAdmin } from "@/types";
import loginArt from "@/assets/theme/mahiru/v3/admin-login.webp";
import { Hide, View } from "@element-plus/icons-vue";

const store = useStore();
const { $route, $constant } = useGlobalProperties();
const router = useRouter();
const { validateRequired } = useFormValidation();

const loadCurrentAdmin = (value: CurrentAdmin): void => {
  store.loadCurrentAdmin(value);
};

const proButton: Component = defineAsyncComponent(() => import("../common/proButton.vue"));

const account: Ref<string> = ref("");
const password: Ref<string> = ref("");
const showPassword = ref(false);

const login = async (): Promise<void> => {
  if (
    !validateRequired({
      [account.value]: "账号",
      [password.value]: "密码",
    })
  ) {
    return;
  }
  const user = {
    account: account.value.trim(),
    password: password.value.trim(),
    isAdmin: true,
  };

  try {
    const res = await api.adminLogin(user);
    loadCurrentAdmin(res);
    account.value = "";
    password.value = "";
    // 从路由参数获取 redirect，如果为空则默认跳转到后台首页
    const redirectPath = ($route.query.redirect as string) || "/backendMain";
    router.push({ path: redirectPath });
  } catch {
    /* ignored */
  }
};
</script>

<style lang="scss" scoped>
.content {
  width: min(1180px, 86vw);
  height: min(760px, 80vh);
  z-index: 1;
  border-radius: 30px;
  background: rgba(255, 255, 255, 0.6);
  border: 1px solid rgba(255, 255, 255, 0.18);
  display: flex;

  .left {
    flex: 1;
    position: relative;

    .sphere {
      position: absolute;
      left: 30%;
      width: 90%;
      z-index: 1;
      animation: sphereAnimation 2s;
      animation-fill-mode: forwards;
      animation-timing-function: ease;
    }

    .people {
      position: absolute;
      left: -50%;
      top: 20%;
      width: 70%;
      z-index: 2;
    }

    .p-animation {
      animation: peopleAnimation 2s;
      animation-fill-mode: forwards;
      animation-timing-function: ease;
    }

    .s-animation {
      animation: sphereAnimation 2s;
      animation-fill-mode: forwards;
      animation-timing-function: ease;
    }
  }

  .right {
    flex: 1;
    position: relative;
    z-index: 12;

    .top {
      width: 80%;
      margin-left: 38px;
      color: rgb(51, 52, 124);
      font-size: 20px;
      font-weight: 600;
      position: absolute;
      left: 50%;
      top: 5%;
      transform: translate(-50%, 0);

      .top-item {
        color: var(--blue2);
        float: left;
        width: 150px;
        height: 40px;
        line-height: 40px;
        text-align: center;
        margin-right: 10px;
        transition: 0.1s;
        border-radius: 50px;
        border: 2px solid var(--red);

        &:hover {
          border: 0;
          background-color: #fff;
          box-shadow: -20px 10px 32px 1px rgba(182, 183, 185, 0.57);
        }
      }
    }

    .form-wrapper {
      width: 60%;
      text-align: right;

      h1 {
        float: left;
        margin: 30px 0;
        color: var(--black5);
      }

      .inputs {
        display: block;
        width: 100%;
        height: 70px;
        margin: 30px 0;
        border-radius: 10px;
        border: 0;
        background-color: rgb(210, 223, 237);
        color: rgb(80, 82, 84);
        outline: none;
        padding: 20px;
        box-sizing: border-box;
        font-size: 20px;
      }

      .password-field {
        position: relative;
        margin: 18px 0;

        .inputs { margin: 0; padding-right: 78px; }
      }

      .password-toggle {
        position: absolute;
        top: 50%;
        right: 12px;
        transform: translateY(-50%);
        border: 1px solid rgb(120 151 123 / 34%);
        border-radius: 999px;
        padding: 6px 12px;
        color: #526a59;
        background: #eef4eb;
        cursor: pointer;

        &:hover { background: #dfead9; }
      }
    }
  }
}

@keyframes sphereAnimation {
  0% {
    width: 10%;
  }
  100% {
    width: 90%;
    transform: translate(-30%, 5%);
  }
}

@keyframes peopleAnimation {
  0% {
    width: 40%;
  }
  100% {
    width: 70%;
    transform: translate(90%, -10%);
  }
}
</style>

<style lang="scss" scoped>
.content {
  overflow: hidden;
  border: 1px solid rgb(120 151 123 / 34%);
  border-radius: 28px;
  background: rgb(255 253 247 / 88%);
  box-shadow: 0 28px 80px rgb(65 99 75 / 16%);
  backdrop-filter: blur(18px);

  .left {
    flex: .92;
    overflow: hidden;
    display: grid;
    place-items: center;
    background: linear-gradient(145deg, #edf3e9, #fffaf3);

    .admin-login-art {
      width: 88%;
      height: 88%;
      object-fit: contain;
      object-position: center;
    }

    .login-art-copy {
      position: absolute;
      left: 34px;
      bottom: 32px;
      display: flex;
      flex-direction: column;
      gap: 6px;
      max-width: 330px;
      padding: 16px 20px;
      border: 1px solid rgb(255 253 247 / 70%);
      border-radius: 18px;
      color: #405247;
      background: rgb(255 253 247 / 82%);
      box-shadow: 0 12px 32px rgb(65 99 75 / 13%);
      backdrop-filter: blur(12px);

      strong { font-family: "STKaiti", "KaiTi", serif; font-size: 24px; }
      span { font-size: 13px; line-height: 1.6; }
    }
  }

  .right {
    background:
      radial-gradient(circle at 100% 0%, rgb(232 184 195 / 24%), transparent 28%),
      linear-gradient(145deg, #f6f9f1, #fffdf7);

    .top {
      color: #405247;

      .top-item {
        color: #41634b;
        border: 1px solid rgb(120 151 123 / 48%);
        background: rgb(255 253 247 / 72%);
        cursor: pointer;

        &:hover {
          border: 1px solid #78977b;
          background: #e6efe1;
          box-shadow: 0 10px 24px rgb(65 99 75 / 12%);
        }
      }
    }

    .form-wrapper {
      text-align: left;

      h1 {
        float: none;
        margin-bottom: 8px;
        color: #405247;
        font-family: "STKaiti", "KaiTi", serif;
        font-size: 34px;
      }

      .form-subtitle {
        margin: 0 0 24px;
        color: #7b8b7f;
        font-size: 13px;
      }

      .inputs {
        height: 54px;
        margin: 18px 0;
        border: 1px solid rgb(120 151 123 / 30%);
        border-radius: 14px;
        color: #405247;
        background: rgb(255 253 247 / 94%);
        box-shadow: 0 7px 18px rgb(65 99 75 / 7%);
        font-size: 16px;

        &:focus {
          border-color: #78977b;
          box-shadow: 0 0 0 4px rgb(120 151 123 / 12%);
        }
      }

      .password-field .inputs { margin: 0; }

      .password-toggle {
        width: 36px;
        height: 36px;
        padding: 0;
        display: grid;
        place-items: center;
        border: 0;
        background: transparent;
        font-size: 19px;

        &:hover { color: #355742; background: #e6efe1; }
      }
    }
  }
}

@media screen and (max-width: 760px) {
  .content {
    width: 92vw;

    .left { display: none; }
    .right .form-wrapper { width: 76%; }
  }
}
</style>
