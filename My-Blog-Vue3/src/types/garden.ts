export interface GardenStatus {
  id?: number;
  statusDate: string;
  mood: string;
  weather: string;
  doing: string;
  music: string;
  quote: string;
  published: boolean;
  createTime?: string;
  updateTime?: string;
}

export type SaveGardenStatusParams = Omit<GardenStatus, "id" | "createTime" | "updateTime">;
