<template>
  <div class="admin-moments">
    <div class="admin-section-head">
      <div><h2>说说管理</h2><p>发布日常文字与图片，前台用户可以点赞和评论。</p></div>
      <el-button type="primary" @click="openEditor()">发布说说</el-button>
    </div>
    <el-table :data="moments" stripe>
      <el-table-column label="内容" min-width="320">
        <template #default="scope"><div class="moment-preview">{{ scope.row.content || "（仅图片）" }}</div></template>
      </el-table-column>
      <el-table-column label="图片" width="90"><template #default="scope">{{ scope.row.imageUrls.length }} 张</template></el-table-column>
      <el-table-column prop="likeCount" label="点赞" width="80" />
      <el-table-column prop="commentCount" label="评论" width="80" />
      <el-table-column label="状态" width="90"><template #default="scope"><el-tag :type="scope.row.status ? 'success' : 'info'">{{ scope.row.status ? "公开" : "隐藏" }}</el-tag></template></el-table-column>
      <el-table-column label="发布时间" width="180"><template #default="scope">{{ formatTime(scope.row.createTime) }}</template></el-table-column>
      <el-table-column label="操作" width="220" fixed="right">
        <template #default="scope">
          <el-button link type="success" @click="openComments(scope.row)">评论管理</el-button>
          <el-button link type="primary" @click="openEditor(scope.row)">编辑</el-button>
          <el-button link type="danger" @click="removeMoment(scope.row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>
    <el-pagination background layout="total, prev, pager, next" :current-page="page.current" :page-size="page.size" :total="page.total" @current-change="changePage" />

    <el-dialog v-model="editorVisible" title="编辑说说" width="min(680px, 92vw)" class="mahiru-dialog">
      <el-input v-model="form.content" type="textarea" :rows="6" maxlength="2000" show-word-limit placeholder="记录今天想分享的事…" />
      <div class="image-list">
        <div v-for="(url, index) in form.imageUrls" :key="url" class="image-item">
          <img :src="url" /><button @click="form.imageUrls.splice(index, 1)">×</button>
        </div>
      </div>
      <uploadPicture v-if="form.imageUrls.length < 9" ResourceType="momentPicture" :maxSize="10" :maxNumber="9" @addPicture="addPicture" />
      <el-switch v-model="form.status" active-text="公开展示" inactive-text="暂时隐藏" />
      <template #footer><el-button @click="editorVisible=false">取消</el-button><el-button type="primary" :loading="saving" @click="submit">保存</el-button></template>
    </el-dialog>

    <el-dialog v-model="commentsVisible" title="说说评论管理" width="min(760px, 94vw)" class="mahiru-dialog">
      <div class="comment-dialog-head">
        <p>{{ selectedMoment?.content || "（仅图片说说）" }}</p>
        <el-tag type="success" effect="plain">{{ momentComments.length }} 条评论</el-tag>
      </div>
      <div v-loading="commentsLoading" class="admin-comment-list">
        <div v-for="comment in momentComments" :key="comment.id" class="admin-comment-row">
          <el-avatar :size="38" :src="comment.avatar || undefined" />
          <div class="comment-main">
            <div><strong>{{ comment.username }}</strong><time>{{ formatTime(comment.createTime) }}</time></div>
            <p>{{ comment.content }}</p>
          </div>
          <el-button type="danger" plain size="small" @click="removeComment(comment)">删除</el-button>
        </div>
        <el-empty v-if="!commentsLoading && !momentComments.length" description="这条说说还没有评论" />
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { defineAsyncComponent, onMounted, ref } from "vue";
import api from "@/api";
import { notifySuccess } from "@/utils/notify";
import { useGlobalProperties } from "@/composables/useGlobalProperties";
import type { Moment, MomentComment, SaveMomentParams } from "@/types";

const uploadPicture = defineAsyncComponent(() => import("../common/uploadPicture.vue"));
const { $confirm } = useGlobalProperties();
const moments = ref<Moment[]>([]);
const page = ref({ current: 1, size: 10, total: 0 });
const editorVisible = ref(false);
const saving = ref(false);
const commentsVisible = ref(false);
const commentsLoading = ref(false);
const selectedMoment = ref<Moment | null>(null);
const momentComments = ref<MomentComment[]>([]);
const form = ref<SaveMomentParams>({ content: "", imageUrls: [], status: true });

const load = async () => { const res = await api.getAdminMomentList(page.value); moments.value = res.list || []; page.value.total = res.totalCount || 0; };
const openEditor = (item?: Moment) => { form.value = item ? { id: item.id, content: item.content, imageUrls: [...item.imageUrls], status: item.status } : { content: "", imageUrls: [], status: true }; editorVisible.value = true; };
const addPicture = (url: string) => { if (form.value.imageUrls.length < 9 && !form.value.imageUrls.includes(url)) form.value.imageUrls.push(url); };
const openComments = async (item: Moment) => {
  selectedMoment.value = item;
  commentsVisible.value = true;
  commentsLoading.value = true;
  try {
    momentComments.value = await api.getAdminMomentComments(item.id);
  } finally {
    commentsLoading.value = false;
  }
};
const removeComment = async (comment: MomentComment) => {
  await $confirm(`确定删除 ${comment.username} 的这条评论吗？`, "删除说说评论", { type: "warning" });
  await api.deleteAdminMomentComment(comment.id);
  momentComments.value = momentComments.value.filter((item) => item.id !== comment.id);
  if (selectedMoment.value && selectedMoment.value.commentCount > 0) selectedMoment.value.commentCount -= 1;
  notifySuccess("评论已删除");
};
const submit = async () => {
  if (saving.value) return;
  saving.value = true;
  const editing = Boolean(form.value.id);
  try {
    await api.saveMoment(form.value);
    await load();
    editorVisible.value = false;
    notifySuccess(editing ? "说说已更新，列表已经同步" : "说说已发布");
  } finally {
    saving.value = false;
  }
};
const removeMoment = async (item: Moment) => { await $confirm("删除后对应点赞和评论也会清理，确定继续吗？", "删除说说", { type: "warning" }); await api.deleteMoment(item.id); notifySuccess("已删除"); load(); };
const changePage = (value: number) => { page.value.current = value; load(); };
const formatTime = (value: string) => new Date(value).toLocaleString("zh-CN", { hour12: false });
onMounted(load);
</script>

<style scoped lang="scss">
.admin-moments { padding: 22px; }
.admin-section-head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 22px; padding: 22px 26px; border-radius: 20px; background: linear-gradient(120deg,#fffdf7,#e6efe1); border: 1px solid #cadbc7; h2 { margin: 0 0 8px; color:#405348; } p { margin:0; color:#748578; } }
.moment-preview { max-width: 520px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.el-pagination { margin-top: 20px; justify-content: flex-end; }
.image-list { display:flex; flex-wrap:wrap; gap:10px; margin:16px 0; }.image-item { position:relative; width:92px; height:92px; img{width:100%;height:100%;object-fit:cover;border-radius:12px;} button{position:absolute;right:-5px;top:-7px;width:24px;height:24px;border:0;border-radius:50%;background:#b96970;color:white;} }
.el-switch { margin-top: 18px; }
.comment-dialog-head { display:flex; align-items:center; justify-content:space-between; gap:18px; margin-bottom:14px; padding:14px 16px; border-radius:14px; background:#edf3e9; color:#526a59; p{margin:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;} }
.admin-comment-list { min-height:120px; max-height:55vh; overflow:auto; display:grid; gap:10px; }
.admin-comment-row { display:grid; grid-template-columns:auto minmax(0,1fr) auto; align-items:center; gap:12px; padding:13px 15px; border:1px solid #d7e2d4; border-radius:14px; background:#fffdf8; }
.comment-main { min-width:0; div{display:flex;align-items:center;gap:10px;} strong{color:#49614f;} time{color:#929e95;font-size:11px;} p{margin:6px 0 0;color:#405348;line-height:1.6;overflow-wrap:anywhere;} }
</style>
