<template>
  <div class="resource-path-list-container">
    <div class="review-page-intro">
      <div><h2>友链审核与资源</h2><p>用户提交的友链会停留在“待审核”，通过后才会出现在前台；拒绝时可以填写原因。</p></div>
      <el-tag type="warning" effect="plain">请在“友链审核”列处理</el-tag>
    </div>
    <div class="resource-path-list-header">
      <div class="header-search">
        <el-select
          @clear="clear"
          clearable
          v-model="pagination.resourceType"
          placeholder="资源类型"
          class="mr10"
        >
          <el-option
            v-for="(item, i) in resourceTypes"
            :key="i"
            :label="item.label"
            :value="item.value"
          />
        </el-select>
        <el-select
          @clear="clear"
          clearable
          v-model="pagination.status"
          placeholder="状态"
          class="mr10"
        >
          <el-option key="1" label="启用" :value="true" />
          <el-option key="2" label="禁用" :value="false" />
        </el-select>
        <el-button type="primary" @click="search()"
          ><el-icon color="white"><Search /></el-icon>搜索</el-button
        >
        <el-button
          v-hasPermi="['user:visit:read']"
          type="primary"
          @click="addResourcePathDialog = true"
          >新增资源</el-button
        >
      </div>
      <el-table
        :data="resourcePaths"
        border
        class="admin-table"
        header-cell-class-name="table-header"
      >
        <el-table-column prop="id" label="ID" width="55" align="center" />
        <el-table-column prop="title" label="标题" align="center" />
        <el-table-column width="130" prop="classify" label="分类" align="center" />
        <el-table-column width="130" prop="type" label="资源类型" align="center" />
        <el-table-column width="200" prop="introduction" label="简介" align="center" />
        <el-table-column label="封面" align="center">
          <template v-slot="scope">
            <el-image
              lazy
              :preview-src-list="[scope.row.cover]"
              class="admin-image-thumb"
              :src="scope.row.cover"
              fit="cover"
            />
          </template>
        </el-table-column>
        <el-table-column width="300" prop="url" label="链接" align="center" />
        <el-table-column label="状态" align="center">
          <template v-slot="scope">
            <el-tag :type="scope.row.status === false ? 'danger' : 'success'" disable-transitions>
              {{ scope.row.status === false ? "禁用" : "启用" }}
            </el-tag>
            <el-switch
              v-if="scope.row.type !== 'friendUrl'"
              class="admin-switch"
              v-hasPermi="['user:visit:read']"
              @click="changeStatus(scope.row)"
              v-model="scope.row.status"
            />
          </template>
        </el-table-column>
        <el-table-column label="友链审核" width="180" align="center">
          <template #default="scope">
            <template v-if="scope.row.type === 'friendUrl'">
              <el-tag :type="scope.row.reviewStatus === 'approved' ? 'success' : scope.row.reviewStatus === 'rejected' ? 'danger' : 'warning'">
                {{ scope.row.reviewStatus === 'approved' ? '已通过' : scope.row.reviewStatus === 'rejected' ? '未通过' : '待审核' }}
              </el-tag>
              <el-button link type="primary" @click="openReview(scope.row)">审核</el-button>
            </template>
          </template>
        </el-table-column>
        <el-table-column label="友人头像" align="center">
          <template v-slot="scope">
            <el-image
              v-if="scope.row.type === 'friendUrl'"
              lazy
              :preview-src-list="[scope.row.friendAvatar]"
              class="admin-image-thumb"
              :src="scope.row.friendAvatar"
              fit="cover"
            />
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
            <el-button v-hasPermi="['user:visit:read']" type="text" @click="handleEdit(scope.row)"
              ><el-icon color="#409eff"><EditPen /></el-icon>编辑</el-button
            >
            <el-button
              style="color: var(--red)"
              v-hasPermi="['user:visit:read']"
              type="text"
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
          layout="total, sizes, prev, pager, next"
          :current-page="pagination.current"
          :page-size="pagination.size"
          :page-sizes="[10, 20, 50, 100]"
          :total="pagination.total"
          @size-change="handleSizeChange"
          @current-change="handlePageChange"
        />
      </div>
    </div>

    <!-- 统一上传弹窗 -->
    <el-dialog
      :title="uploadDialogTitle"
      v-model="uploadDialogVisible"
      width="25%"
      :append-to-body="true"
      destroy-on-close
      center
    >
      <div>
        <uploadPicture
          :ResourceType="uploadResourceType"
          @addPicture="handleUploadSuccess"
          :maxSize="10"
          :maxNumber="1"
          :listType="uploadListType"
          :accept="uploadAccept"
        />
      </div>
    </el-dialog>

    <el-dialog v-model="reviewDialog" title="审核友链申请" width="min(480px, 92vw)" class="mahiru-dialog">
      <el-radio-group v-model="reviewForm.status">
        <el-radio label="approved">通过并公开</el-radio>
        <el-radio label="rejected">不通过</el-radio>
      </el-radio-group>
      <el-input v-if="reviewForm.status === 'rejected'" v-model="reviewForm.reason" type="textarea" :rows="4" maxlength="500" show-word-limit placeholder="请填写不通过的原因，申请人可以看到" />
      <template #footer><el-button @click="reviewDialog=false">取消</el-button><el-button type="primary" @click="submitReview">保存审核结果</el-button></template>
    </el-dialog>

    <el-dialog
      class="resource-path-dialog"
      title="娱乐资源"
      v-model="addResourcePathDialog"
      width="50%"
      :before-close="clearDialog"
      :append-to-body="true"
      center
    >
      <div class="content">
        <div class="form">
          <div class="form-title">标题：</div>
          <el-input maxlength="60" v-model="resourcePath.title" />
          <div class="form-classify">分类：</div>
          <el-input
            :disabled="!['lovePhoto', 'funny', 'favorites'].includes(resourcePath.type)"
            maxlength="30"
            v-model="resourcePath.classify"
          />
          <div class="form-introduction">简介：</div>
          <el-input
            :disabled="!['friendUrl', 'favorites'].includes(resourcePath.type)"
            maxlength="1000"
            v-model="resourcePath.introduction"
          />
          <div class="form-cover">封面：</div>
          <div class="form-cover-input">
            <el-input v-model="resourcePath.cover" />
            <div class="form-cover-button-wrap">
              <proButton
                :info="'上传封面'"
                @click="addResourcePathCover()"
                :before="$constant.before_color_1"
                :after="$constant.after_color_1"
              />
            </div>
          </div>
          <div class="form-url">链接：</div>
          <div class="form-url-input">
            <el-input
              :disabled="!['friendUrl', 'funny', 'favorites'].includes(resourcePath.type)"
              v-model="resourcePath.url"
            />
            <div
              v-if="!['friendUrl', 'favorites'].includes(resourcePath.type)"
              class="form-url-button-wrap"
            >
              <proButton
                :info="'上传文件'"
                @click="addResourcePathUrl()"
                :before="$constant.before_color_1"
                :after="$constant.after_color_1"
              />
            </div>
          </div>
          <div class="form-type">资源类型：</div>
          <el-select clearable v-model="resourcePath.type" placeholder="资源路径类型" class="mr10">
            <el-option
              v-for="(item, i) in resourceTypes"
              :key="i"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
          <div class="form-friend-avatar">友人头像：</div>
          <div class="form-friend-avatar-input">
            <el-input
              :disabled="!['friendUrl'].includes(resourcePath.type)"
              v-model="resourcePath.friendAvatar"
            />
            <div class="form-friend-avatar-button-wrap">
              <proButton
                :info="'上传头像'"
                @click="addFriendAvatar()"
                :before="$constant.before_color_1"
                :after="$constant.after_color_1"
              />
            </div>
          </div>
        </div>
        <div class="button-wrap myCenter">
          <proButton
            :info="'提交'"
            @click="addResourcePath()"
            :before="$constant.before_color_1"
            :after="$constant.after_color_1"
          />
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, defineAsyncComponent, type Ref } from "vue";
import { useGlobalProperties } from "@/composables/useGlobalProperties";
import { notifySuccess, notifyError } from "@/utils/notify";
import api from "@/api";
import type { ResourcePath } from "@/types/resource";
import type { PaginationResponse } from "@/types/api";

const uploadPicture = defineAsyncComponent(() => import("../common/uploadPicture.vue"));
const proButton = defineAsyncComponent(() => import("../common/proButton.vue"));

const { $common, $constant, $confirm } = useGlobalProperties();

interface ResourceTypeOption {
  label: string;
  value: string;
}

interface PaginationState {
  current: number;
  size: number;
  total: number;
  resourceType: string;
  status: boolean | null;
}

interface ResourcePathForm {
  id?: number;
  title: string;
  classify: string;
  introduction: string;
  cover: string;
  url: string;
  type: string;
  friendAvatar: string;
}

type UploadType = "cover" | "friendAvatar" | "file";
type UploadListType = "picture" | "text";

const resourceTypes: Ref<ResourceTypeOption[]> = ref([
  { label: "友链", value: "friendUrl" },
  { label: "相册", value: "lovePhoto" },
  { label: "音乐", value: "funny" },
  { label: "收藏夹", value: "favorites" },
]);
const pagination: Ref<PaginationState> = ref({
  current: 1,
  size: 10,
  total: 0,
  resourceType: "",
  status: null,
});
const resourcePaths: Ref<ResourcePath[]> = ref([]);
const uploadDialogVisible: Ref<boolean> = ref(false);
const uploadDialogTitle: Ref<string> = ref("");
const uploadType: Ref<UploadType | ""> = ref("");
const uploadResourceType: Ref<string> = ref(""); //'friendUrlUrl', 'friendUrl', 'friendAvatar', 'funny', 'funnyUrl', 'favorites', 'favoritesUrl', 'lovePhoto'
const uploadListType: Ref<UploadListType> = ref("picture");
const uploadAccept: Ref<string> = ref("image/*");
const addResourcePathDialog: Ref<boolean> = ref(false);
const reviewDialog = ref(false);
const reviewForm = ref<{ id: number; status: "approved" | "rejected"; reason: string }>({ id: 0, status: "approved", reason: "" });
const isUpdate: Ref<boolean> = ref(false);
const resourcePath: Ref<ResourcePathForm> = ref({
  title: "",
  classify: "",
  introduction: "",
  cover: "",
  url: "",
  type: "",
  friendAvatar: "",
});

onMounted(() => {
  getResourcePaths();
});

// 统一处理上传成功
const handleUploadSuccess = (res: string): void => {
  if (uploadType.value === "friendAvatar") {
    resourcePath.value.friendAvatar = res;
  } else if (uploadType.value === "cover") {
    resourcePath.value.cover = res;
  } else if (uploadType.value === "file") {
    resourcePath.value.url = res;
  }
  uploadDialogVisible.value = false;
  uploadType.value = "";
};

// 上传文件（音乐等）
const addResourcePathUrl = (): void => {
  if (addResourcePathDialog.value === false) {
    return;
  }
  if (!["funny", "favorites", "friendUrl"].includes(resourcePath.value.type)) {
    notifyError("请选择资源类型！");
    return;
  }
  uploadType.value = "file";
  uploadDialogTitle.value = "上传文件";
  uploadResourceType.value = resourcePath.value.type + "Url";
  uploadListType.value = "text";
  uploadAccept.value = "image/*, video/*, audio/*";
  uploadDialogVisible.value = true;
};

// 上传封面
const addResourcePathCover = (): void => {
  if (addResourcePathDialog.value === false) {
    return;
  }
  if ($common.isEmpty(resourcePath.value.type)) {
    notifyError("请选择资源类型！");
    return;
  }
  uploadType.value = "cover";
  uploadDialogTitle.value = "上传封面";
  uploadResourceType.value = resourcePath.value.type;
  uploadListType.value = "picture";
  uploadAccept.value = "image/*";
  uploadDialogVisible.value = true;
};

// 上传友人头像
const addFriendAvatar = (): void => {
  if (addResourcePathDialog.value === false) {
    return;
  }
  if (!["friendUrl"].includes(resourcePath.value.type)) {
    notifyError("请选择资源类型！");
    return;
  }
  uploadType.value = "friendAvatar";
  uploadDialogTitle.value = "上传友人头像";
  uploadResourceType.value = "friendAvatar";
  uploadListType.value = "picture";
  uploadAccept.value = "image/*";
  uploadDialogVisible.value = true;
};

const addResourcePath = async (): Promise<void> => {
  if ($common.isEmpty(resourcePath.value.title) || $common.isEmpty(resourcePath.value.type)) {
    notifyError("标题和资源类型不能为空！");
    return;
  }

  try {
    if (isUpdate.value) {
      await api.updateResourcePath({ ...resourcePath.value, id: resourcePath.value.id! });
    } else {
      await api.saveResourcePath(resourcePath.value);
    }
    notifySuccess("保存成功！");
    addResourcePathDialog.value = false;
    clearDialog();
    search(pagination.value.current);
  } catch {
    /* ignored */
  }
};

const search = (cur?: number): void => {
  pagination.value.total = 0;
  pagination.value.current = cur || 1;
  getResourcePaths();
};

const getResourcePaths = async (): Promise<void> => {
  try {
    const res: PaginationResponse<ResourcePath> = await api.getResourcePathList(pagination.value);
    resourcePaths.value = res.list || [];
    pagination.value.total = res.totalCount || 0;
  } catch {
    /* ignored */
  }
};

const changeStatus = async (item: ResourcePath): Promise<void> => {
  try {
    await api.updateResourcePath({ ...item, id: item.id });
    notifySuccess("修改成功！");
  } catch {
    /* ignored */
  }
};

const openReview = (item: ResourcePath): void => {
  reviewForm.value = { id: item.id, status: item.reviewStatus === "rejected" ? "rejected" : "approved", reason: item.reviewReason || "" };
  reviewDialog.value = true;
};

const submitReview = async (): Promise<void> => {
  if (reviewForm.value.status === "rejected" && !reviewForm.value.reason.trim()) {
    notifyError("不通过时请填写原因");
    return;
  }
  await api.reviewFriendApplication(reviewForm.value);
  notifySuccess("审核结果已保存");
  reviewDialog.value = false;
  getResourcePaths();
};

const handlePageChange = (val: number): void => {
  pagination.value.current = val;
  getResourcePaths();
};

const handleSizeChange = (val: number): void => {
  pagination.value.size = val;
  getResourcePaths();
};

const handleDelete = async (item: ResourcePath): Promise<void> => {
  try {
    await $confirm("确认删除？", "提示", {
      confirmButtonText: "确定",
      cancelButtonText: "取消",
      type: "warning",
      center: true,
    });

    await api.deleteResourcePath(item.id);
    search(pagination.value.current);
    notifySuccess("删除成功！");
  } catch (error) {
    if (error === "cancel") {
      notifySuccess("已取消删除！");
    }
  }
};

const handleEdit = (item: ResourcePath): void => {
  resourcePath.value = JSON.parse(JSON.stringify(item));
  addResourcePathDialog.value = true;
  isUpdate.value = true;
};

const clearDialog = (): void => {
  isUpdate.value = false;
  addResourcePathDialog.value = false;
  resourcePath.value = {
    title: "",
    classify: "",
    introduction: "",
    cover: "",
    url: "",
    type: "",
    friendAvatar: "",
  };
};

const clear = (): void => {
  pagination.value.status = null;
  getResourcePaths();
};
</script>

<style lang="scss">
.review-page-intro {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  margin-bottom: 18px;
  padding: 20px 24px;
  border: 1px solid #cbdac7;
  border-radius: 18px;
  color: #405348;
  background: linear-gradient(125deg, #fffdf7, #e9f1e4);

  h2 { margin: 0 0 6px; }
  p { margin: 0; color: #78887b; }
}

.resource-path-dialog {
  .content {
    .form {
      .form-title {
        margin-bottom: 5px;
      }

      .form-classify,
      .form-introduction,
      .form-cover,
      .form-url,
      .form-type,
      .form-friend-avatar {
        margin-top: 10px;
        margin-bottom: 5px;
      }

      .form-cover-input,
      .form-url-input,
      .form-friend-avatar-input {
        display: flex;

        .form-cover-button-wrap,
        .form-url-button-wrap,
        .form-friend-avatar-button-wrap {
          width: 66px;
          margin: 3.5px 0 0 10px;
        }
      }
    }

    .button-wrap {
      display: flex;
      margin-top: 30px;
    }
  }
}
</style>
