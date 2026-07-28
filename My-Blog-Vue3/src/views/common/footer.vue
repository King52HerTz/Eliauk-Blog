<template>
  <footer id="footer">
    <div id="footer_icons" class="myCenter">
      <div>
        <a
          class="icon_link myCenter"
          data-pjax-state=""
          href="javascript:;"
          @click="toUrl('/about')"
          title="个人主页"
        >
          <i class="iconfont icon-zhinanzhen"></i>
        </a>
        <a
          @click="copy(1)"
          class="icon_link contact-qq myCenter"
          href="javascript:;"
          title="联系QQ"
          data-pjax-state=""
        >
          <i class="iconfont icon-qq"></i>
        </a>
        <a
          @click="copy(2)"
          class="icon_link contact-wechat myCenter"
          href="javascript:;"
          title="联系微信"
          data-pjax-state=""
        >
          <i class="iconfont icon-weixin"></i>
        </a>
        <a
          class="icon_link myCenter"
          href="https://blog.csdn.net/LDM52HerTz?spm=1010.2135.3001.5343"
          title="CSDN主页"
          data-pjax-state=""
        >
          <i class="iconfont icon-csdn"> </i>
        </a>
      </div>
      <img
        class="footer_logo entered loaded"
        src="/title.jpg"
        data-lazy-src="/title.jpg"
        data-ll-status="loaded"
      />
      <div>
        <a
          class="icon_link myCenter"
          target="_blank"
          rel="noopener"
          href="https://github.com/King52HerTz"
          title="Github主页"
        >
          <i class="iconfont icon-github"></i>
        </a>
        <a
          class="icon_link myCenter"
          target="_blank"
          rel="noopener"
          href="https://space.bilibili.com/622766790?spm_id_from=333.1007.0.0"
          title="哔哩哔哩主页"
        >
          <i class="iconfont icon-wf_Bzhan"></i>
        </a>
        <a
          class="icon_link myCenter"
          target="_blank"
          rel="noopener"
          href="https://travellings.link"
          title="随机跳转到另一个加入开往的网页"
        >
          <i class="iconfont icon-huochepiao"></i>
        </a>
        <a
          class="icon_link myCenter"
          target="_blank"
          rel="noopener"
          href="https://www.foreverblog.cn/go.html"
          title="随机访问十年之约友链博客"
        >
          <i class="iconfont icon-AppIcon"></i>
        </a>
      </div>
    </div>
    <div id="footer_content">
      <div class="footer-group">
        <h3 class="footer-title">直达</h3>
        <div class="footer-links">
          <a class="footer-item" @click="toUrl('/tools')" href="javascript:;" data-pjax-state=""
            >百宝箱</a
          >
          <a class="footer-item" @click="toUrl('/friend')" href="javascript:;" data-pjax-state=""
            >友链</a
          >
          <a class="footer-item" @click="toUrl('/message')" href="javascript:;" data-pjax-state=""
            >留言墙</a
          >
          <a class="footer-item" @click="toUrl('/travel')" href="javascript:;" data-pjax-state=""
            >相册</a
          >
          <a class="footer-item" @click="toUrl('/funny')" href="javascript:;" data-pjax-state=""
            >音乐厅</a
          >
        </div>
      </div>
      <div class="footer-group">
        <h3 class="footer-title">分类</h3>
        <div class="footer-links">
          <a
            v-for="sort in normalFooterSorts"
            :key="sort.id"
            class="footer-item"
            @click="toUrl(`/sort?sortId=${sort.id}`)"
            href="javascript:;"
            data-pjax-state=""
            >{{ sort.sortName }}</a
          >
          <a class="footer-item" @click="toUrl('/sort')" href="javascript:;" data-pjax-state=""
            >查看全部</a
          >
        </div>
      </div>
      <div class="footer-group" id="friend-links-in-footer">
        <h3 class="footer-title">友链</h3>
        <div class="footer-links">
          <a
            v-for="friend in footerFriendLinks"
            :key="friend.id"
            class="footer-item"
            target="_blank"
            rel="noopener"
            :href="friend.url || 'javascript:;'"
            >{{ friend.title }}</a
          >
          <a class="footer-item" @click="toUrl('/friend')" href="javascript:;" data-pjax-state=""
            >查看更多</a
          >
        </div>
      </div>
    </div>
    <div id="footer-bottom">
      <div class="footer-bottom-content">
        <div class="footer-bottom-left">
          <span
            >Copyright © 2026 By
            <a
              data-pjax-state=""
              href="javascript:;"
              @click="toUrl('/')"
              :title="`点击访问${constant.siteName}的主页`"
              >{{ constant.siteName }}
            </a>
          </span>
          <div>
            <a
              class="footer-bottom-link"
              target="_blank"
              href="https://www.aliyun.com/"
              title="阿里云提供图片存储和网站托管"
              >阿里云</a
            >
            <a
              class="footer-bottom-link"
              target="_blank"
              href="https://tongji.baidu.com/"
              title="百度统计提供用户访问统计"
              >百度统计</a
            >
            <a
              class="footer-bottom-link"
              target="_blank"
              href="https://vercel.com/"
              title="Vercel提供镜像站托管"
              >Vercel</a
            >
            <a
              class="footer-bottom-link"
              target="_blank"
              href="https://github.com/"
              title="Github提供源码托管"
              >Github</a
            >
          </div>
        </div>
        <div class="footer-bottom-right">
          <div id="runtime" title="本站已运行">本站已运行：{{ countdownChange }}</div>
          <div>
            <a
              class="footer-bottom-link"
              target="_blank"
              href="https://www.java.com/"
              title="语言"
              >Java</a
            >
            <a
              class="footer-bottom-link"
              target="_blank"
              href="https://www.python.org/"
              title="语言"
              >Python</a
            >
            <a
              class="footer-bottom-link"
              target="_blank"
              href="https://cn.vuejs.org/"
              title="框架"
              >Vue3</a
            >
            <a
              class="footer-bottom-link"
              target="_blank"
              rel="noopener"
              href="https://beian.miit.gov.cn/"
              title="备案号"
              >湘ICP备2026003086号-2</a
            >
            <a
              class="footer-bottom-link footer-beian-link"
              target="_blank"
              rel="noreferrer noopener"
              :href="publicSecurityBeian.href"
              title="公安备案号"
            >
              <img
                class="footer-beian-icon"
                :src="publicSecurityBeian.icon"
                alt="公安备案图标"
                loading="lazy"
              />
              <span>{{ publicSecurityBeian.text }}</span>
            </a>
          </div>
        </div>
      </div>
    </div>
  </footer>
</template>

<script setup lang="ts">
import api from "@/api";
import type { GetResourcePathListParams, ResourcePath, SortInfo } from "@/types";
import { SortType } from "@/types";
import { notifySuccess } from "@/utils/notify";
import { computed, ref, onMounted, onBeforeUnmount } from "vue";
import { useGlobalProperties } from "@/composables/useGlobalProperties";
import { useRouter } from "vue-router";
import constant from "@/utils/constant";

const router = useRouter();
const { $common } = useGlobalProperties();

const countdownTime = ref<string>("2026-05-25 00:00:00");
const countdownChange = ref<string>("");
const countdownTimer = ref<ReturnType<typeof setInterval> | null>(null);
const footerSorts = ref<SortInfo[]>([]);
const footerFriends = ref<ResourcePath[]>([]);
const publicSecurityBeian = {
  href: "https://beian.mps.gov.cn/#/query/webSearch?code=43102402000063",
  text: "湘公网安备43102402000063号",
  icon: "https://www.beian.gov.cn/img/new/gongan.png",
};

const footerFriendParams: GetResourcePathListParams = {
  resourceType: "friendUrl",
  noPagination: true,
};

const normalFooterSorts = computed(() =>
  [...footerSorts.value]
    .filter((sort) => sort.sortType === SortType.Normal)
    .sort((a, b) => {
      const aPriority = a.priority ?? Number.MAX_SAFE_INTEGER;
      const bPriority = b.priority ?? Number.MAX_SAFE_INTEGER;

      if (aPriority !== bPriority) {
        return aPriority - bPriority;
      }

      return a.id - b.id;
    })
);

const footerFriendLinks = computed(() => footerFriends.value.slice(0, 4));

onMounted(() => {
  countdown();
  void fetchFooterData();
  countdownTimer.value = setInterval(() => {
    countdown();
  }, 1000);
});

onBeforeUnmount(() => {
  if (countdownTimer.value) {
    clearInterval(countdownTimer.value);
    countdownTimer.value = null;
  }
});

const toUrl = (path: string): void => {
  router.push(path);
};

const fetchFooterData = async (): Promise<void> => {
  const [sortResult, friendResult] = await Promise.allSettled([
    api.getSortInfo(),
    api.getClientResourcePathList(footerFriendParams),
  ]);

  if (sortResult.status === "fulfilled") {
    footerSorts.value = sortResult.value || [];
  }

  if (friendResult.status === "fulfilled") {
    footerFriends.value = friendResult.value.list || [];
  }
};

const copy = async (val: number): Promise<void> => {
  const number = val === 1 ? constant.qqNumber : constant.wechatId;
  const text = val === 1 ? "QQ" : "微信";
  try {
    await navigator.clipboard.writeText(number);
  } catch {
    const aux = document.createElement("input");
    aux.setAttribute("value", number);
    document.body.appendChild(aux);
    aux.select();
    document.execCommand("copy");
    document.body.removeChild(aux);
  }
  notifySuccess(`本博主的${text}已经到你的剪贴板啦，快加入我们吧~~🎉`);
};

const countdown = (): void => {
  if ($common.isEmpty(countdownTime.value)) {
    return;
  }
  const countdownResult = $common.countdown(countdownTime.value);
  countdownChange.value =
    countdownResult.d +
    "天" +
    countdownResult.h +
    "时" +
    countdownResult.m +
    "分" +
    countdownResult.s +
    "秒";
  countdownChange.value = countdownChange.value.replace(/-/g, " ");
};
</script>

<style lang="scss" scoped>
#footer_icons,
#footer_content {
  margin: auto;
  background: var(--background);
}

#footer_icons {
  padding-top: 2rem;
  flex-wrap: wrap;

  > div {
    display: flex;
  }

  img.footer_logo {
    border-style: none;
    border-radius: 50%;
    width: 60px;
    height: 60px;
    margin: 0 1rem;
    filter: drop-shadow(0 0 12px var(--blue22));
    transition: all 0.25s;

    &:hover {
      transform: scale(1.1);
      transition-duration: 0.4s;
    }
  }

  a {
    text-decoration: none;
    word-wrap: break-word;
    transition: all 0.2s;
    overflow-wrap: break-word;
  }

  .icon_link {
    height: 40px;
    width: 40px;
    margin: 1rem;
    background-color: var(--fontColor);
    border-radius: 50%;

    i {
      font-size: 20px;
      color: var(--favoriteBg);
    }

    &:hover {
      background: var(--red);
    }
  }
}

#footer_content {
  display: flex;
  justify-content: space-between;
  flex-wrap: wrap;
  padding: 0 10rem 2rem;

  .footer-group {
    min-width: 120px;
    text-align: center;
  }

  .footer-title {
    color: var(--fontColor);
  }

  .footer-links {
    display: flex;
    flex-direction: column;
  }

  .footer-item {
    font-size: 1rem;
    line-height: 1.7;
    color: var(--fontColor);

    &:hover {
      color: var(--red);
    }
  }
}

#footer-bottom {
  padding: 1rem;
  background: var(--background);
  z-index: 2;

  .footer-bottom-content {
    display: flex;
    justify-content: space-between;
    max-width: 1100px;
    width: 100%;
    margin: 0 auto;
    flex-wrap: wrap;
  }

  .footer-bottom-left {
    a {
      margin-left: 5px;
    }
  }

  .footer-bottom-left,
  .footer-bottom-right {
    display: flex;
    flex-direction: column;
  }

  .footer-bottom-content * {
    font-size: 17px;
    white-space: nowrap;
    color: var(--fontColor);
  }

  .footer-bottom-left div,
  .footer-bottom-right div,
  .footer-bottom-left span,
  .footer-bottom-right span {
    display: flex;
    align-items: center;
  }

  a {
    display: flex;
    align-items: center;

    &:not(:first-child)::before {
      content: "|";
      font-size: 14px;
      line-height: 2.45;
      margin: 0 10px;
    }

    &:hover {
      color: var(--red);

      &:not(:first-child)::before {
        color: var(--fontColor);
      }
    }
  }

  .footer-bottom-right div {
    justify-content: flex-end;
  }

  .footer-beian-link {
    gap: 4px;
  }

  .footer-beian-icon {
    width: 18px;
    height: 18px;
    flex-shrink: 0;
  }
}

@media screen and (max-width: 768px) {
  #footer-bottom {
    padding: 1rem 12px;

    .footer-bottom-content {
      max-width: 100%;
      overflow: hidden;
      gap: 12px;
    }

    .footer-bottom-content * {
      font-size: 13px;
      white-space: normal;
    }

    .footer-bottom-left,
    .footer-bottom-right {
      width: 100%;
      align-items: center;

      > div,
      > span {
        max-width: 100%;
        flex-wrap: wrap;
        justify-content: center;
      }
    }

    .footer-beian-link {
      max-width: 100%;
      text-align: center;
    }
  }

  #footer_icons img.footer_logo {
    display: none;
  }

  #footer_content {
    padding: 1rem;

    .footer-group {
      text-align: center;
    }

    #friend-links-in-footer h3 {
      padding-left: 10px;
    }
  }
}
</style>
