import http from "@/utils/request";
import constant from "@/utils/constant";
import apiWrapper from "./tool/apiWrapper";
import type { Moment, MomentComment, MomentListParams, SaveMomentParams, PaginationResponse } from "@/types";

export const getMomentList = (params: MomentListParams): Promise<PaginationResponse<Moment>> =>
  apiWrapper(() => http.post(`${constant.baseURL}/moment/list`, params), "获取说说失败");

export const getAdminMomentList = (params: MomentListParams): Promise<PaginationResponse<Moment>> =>
  apiWrapper(() => http.post(`${constant.baseURL}/admin/moment/list`, params), "获取说说管理列表失败");

export const saveMoment = (params: SaveMomentParams): Promise<Moment> =>
  apiWrapper(() => http.post(`${constant.baseURL}/admin/moment/save`, params), "保存说说失败");

export const deleteMoment = (id: number): Promise<void> =>
  apiWrapper(() => http.post(`${constant.baseURL}/admin/moment/delete`, { id }), "删除说说失败", { allowEmpty: true });

export const toggleMomentLike = (id: number): Promise<{ liked: boolean; likeCount: number; likers: Array<{ userId: number; username: string }> }> =>
  apiWrapper(() => http.post(`${constant.baseURL}/moment/like`, { id }), "点赞失败");

export const getMomentComments = (momentId: number): Promise<MomentComment[]> =>
  apiWrapper(() => http.post(`${constant.baseURL}/moment/comment/list`, { momentId }), "获取评论失败");

export const addMomentComment = (momentId: number, content: string): Promise<MomentComment> =>
  apiWrapper(() => http.post(`${constant.baseURL}/moment/comment/add`, { momentId, content }), "评论发布失败");

export const deleteMomentComment = (id: number): Promise<void> =>
  apiWrapper(() => http.post(`${constant.baseURL}/moment/comment/delete`, { id }), "评论删除失败", { allowEmpty: true });

export const getAdminMomentComments = (momentId: number): Promise<MomentComment[]> =>
  apiWrapper(() => http.post(`${constant.baseURL}/admin/moment/comment/list`, { momentId }), "获取说说评论失败");

export const deleteAdminMomentComment = (id: number): Promise<void> =>
  apiWrapper(() => http.post(`${constant.baseURL}/admin/moment/comment/delete`, { id }), "删除说说评论失败", { allowEmpty: true });

export default { getMomentList, getAdminMomentList, saveMoment, deleteMoment, toggleMomentLike, getMomentComments, addMomentComment, deleteMomentComment, getAdminMomentComments, deleteAdminMomentComment };
