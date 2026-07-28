<template>
  <div class="admin-shell">
    <myHeader />
    <sidebar />
    <div class="content-box">
      <div class="content">
        <router-view />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import myHeader from "../common/myHeader.vue";
import sidebar from "../common/sidebar.vue";
</script>

<style lang="scss" scoped>
.content-box {
  position: fixed;
  left: 200px;
  right: 0;
  top: 70px;
  bottom: 0;
  background:
    radial-gradient(circle at 100% 0%, rgb(232 184 195 / 18%), transparent 26%),
    linear-gradient(145deg, #eef4e9, #fffdf7 58%, #f4eee0);
  transition: left 0.3s ease-in-out;

  .content {
    width: auto;
    height: 100%;
    padding: 30px clamp(18px, 3vw, 42px);
    overflow-y: scroll;
  }
}

@media screen and (max-width: 820px) {
  .content-box {
    left: 72px;

    .content { padding: 18px 12px; }
  }
}
</style>
