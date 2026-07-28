<template>
  <div class="tree-hole-list-container">
    <header class="message-admin-heading">
      <img :src="messageWallIcon" alt="" />
      <div>
        <h1>留言墙管理</h1>
        <p>查看登录用户留下的便利贴，并进行内容维护。</p>
      </div>
      <span>共 {{ pagination.total }} 条留言</span>
    </header>
    <el-table :data="treeHoles" border class="admin-table" header-cell-class-name="table-header">
      <el-table-column prop="id" label="ID" width="55" align="center" />
      <el-table-column prop="username" label="用户" align="center" />
      <el-table-column label="头像" align="center">
        <template v-slot="scope">
          <el-image
            :preview-src-list="[scope.row.avatar]"
            lazy
            class="admin-image-thumb"
            :src="scope.row.avatar || webInfo.avatar"
            fit="cover"
          />
        </template>
      </el-table-column>
      <el-table-column prop="message" label="留言内容" min-width="260">
        <template v-slot="scope">
          <div class="message-preview">{{ scope.row.message }}</div>
        </template>
      </el-table-column>
      <el-table-column
        :formatter="$common.formatter"
        prop="createTime"
        label="创建时间"
        align="center"
      />
      <el-table-column label="操作" width="180" align="center">
        <template v-slot="scope">
          <el-button
            v-hasPermi="['user:visit:read']"
            type="text"
            style="color: green"
            @click="addProWords(scope.row)"
          >
            <el-icon color="green"><CirclePlusFilled /></el-icon>
            添加违禁词
          </el-button>
          <el-button
            v-hasPermi="['user:visit:read']"
            type="text"
            style="color: var(--red)"
            @click="handleDelete(scope.row)"
          >
            <el-icon color="var(--red)"><Delete /></el-icon>
            删除
          </el-button>
        </template>
      </el-table-column>
    </el-table>
    <div class="admin-pagination">
      <el-pagination
        background
        layout="total, prev, pager, next"
        :current-page="pagination.current"
        :page-size="pagination.size"
        :total="pagination.total"
        @current-change="handlePageChange"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { notifySuccess } from "@/utils/notify";
import api from "@/api";
import { ref, onMounted, computed, type Ref, type ComputedRef } from "vue";
import { useGlobalProperties } from "@/composables/useGlobalProperties";
import { useStore } from "@/stores";
import type { TreeHole } from "@/types/webInfo";
import type { PaginationResponse } from "@/types/api";
import type { WebInfo } from "@/types/webInfo";
import messageWallIcon from "@/assets/theme/mahiru/v2/sub-message.png";

interface PaginationState {
  current: number;
  size: number;
  total: number;
}

type TreeHoleWithUsername = TreeHole;

const store = useStore();
const { $common, $confirm } = useGlobalProperties();

const webInfo: ComputedRef<WebInfo> = computed(() => store.webInfo);

const pagination: Ref<PaginationState> = ref({
  current: 1,
  size: 10,
  total: 0,
});

const treeHoles: Ref<TreeHoleWithUsername[]> = ref([]);

onMounted(() => {
  getTreeHoles();
});

const getTreeHoles = async (): Promise<void> => {
  try {
    const res = (await api.getAdminMessageWallList(
      pagination.value
    )) as PaginationResponse<TreeHoleWithUsername>;
    treeHoles.value = res.list || [];
    pagination.value.total = res.totalCount || 0;
  } catch {
    /* ignored */
  }
};

const handlePageChange = (val: number): void => {
  pagination.value.current = val;
  getTreeHoles();
};

const handleDelete = (item: TreeHoleWithUsername): void => {
  $confirm("确定要删除这条留言吗？", "提示", {
    confirmButtonText: "确定",
    cancelButtonText: "取消",
    type: "warning",
    center: true,
  })
    .then(() => {
      doDelete(item);
    })
    .catch(() => {
      notifySuccess("已取消删除！");
    });
};

const doDelete = async (item: TreeHoleWithUsername): Promise<void> => {
  try {
    await api.deleteTreeHole(item.id);
    pagination.value.current = 1;
    await getTreeHoles();
    notifySuccess("删除成功！");
  } catch {
    /* ignored */
  }
};

const addProWords = (item: TreeHoleWithUsername): void => {
  $confirm("确定要添加为违禁词吗？", "提示", {
    confirmButtonText: "确定",
    cancelButtonText: "取消",
    type: "warning",
    center: true,
  }).then(async () => {
    try {
      await api.addProhibitedWord({
        message: item.message,
        username: item.username,
        avatar: item.avatar,
      });
      // 添加成功后删除树洞
      await doDelete(item);
    } catch {
      /* ignored */
    }
  });
};
</script>

<style lang="scss" scoped>
.tree-hole-list-container {
  .message-admin-heading {
    display: flex;
    align-items: center;
    gap: 16px;
    margin: 6px 0 22px;
    padding: 18px 22px;
    border: 1px solid rgb(120 151 123 / 34%);
    border-radius: 20px;
    color: #405247;
    background: linear-gradient(135deg, rgb(255 253 247 / 96%), rgb(226 236 220 / 88%));
    box-shadow: 0 14px 32px rgb(65 99 75 / 10%);

    img {
      width: 62px;
      height: 62px;
      object-fit: contain;
    }

    h1 {
      margin: 0 0 4px;
      font-size: 23px;
      font-family: "STKaiti", "KaiTi", serif;
    }

    p {
      margin: 0;
      color: #75877a;
      font-size: 13px;
    }

    > span {
      margin-left: auto;
      padding: 7px 12px;
      border-radius: 999px;
      color: #41634b;
      background: rgb(255 253 247 / 78%);
    }
  }

  .message-preview {
    position: relative;
    padding: 12px 14px;
    border-radius: 4px 14px 14px 14px;
    color: #405247;
    line-height: 1.65;
    background: #eef3df;
    box-shadow: 0 6px 14px rgb(65 99 75 / 8%);
  }
}
</style>
