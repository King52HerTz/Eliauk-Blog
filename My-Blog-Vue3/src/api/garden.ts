import http from "../utils/request";
import constant from "../utils/constant";
import apiWrapper from "./tool/apiWrapper";
import type { GardenStatus, SaveGardenStatusParams } from "@/types";

export function getTodayGardenStatus(): Promise<GardenStatus | null> {
  return apiWrapper(
    () => http.post<GardenStatus | null>(`${constant.baseURL}/garden/today`, {}),
    "今日庭院暂时没有打开",
    { allowEmpty: true, silent: true }
  );
}

export function getAdminGardenStatus(statusDate: string): Promise<GardenStatus> {
  return apiWrapper(
    () => http.post<GardenStatus>(`${constant.baseURL}/admin/garden/get`, { statusDate }),
    "读取庭院状态失败"
  );
}

export function saveGardenStatus(params: SaveGardenStatusParams): Promise<GardenStatus> {
  return apiWrapper(
    () => http.post<GardenStatus>(`${constant.baseURL}/admin/garden/save`, params),
    "保存庭院状态失败"
  );
}

export default {
  getTodayGardenStatus,
  getAdminGardenStatus,
  saveGardenStatus,
};
