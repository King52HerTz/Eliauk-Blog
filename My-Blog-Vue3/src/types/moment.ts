export interface Moment {
  id: number;
  userId: number;
  username: string;
  avatar: string | null;
  content: string;
  imageUrls: string[];
  status: boolean;
  likeCount: number;
  commentCount: number;
  liked: boolean;
  likers: Array<{ userId: number; username: string }>;
  createTime: string;
  updateTime: string;
}

export interface MomentComment {
  id: number;
  momentId: number;
  userId: number;
  username: string;
  avatar: string | null;
  content: string;
  createTime: string;
}

export interface MomentListParams { current?: number; size?: number }
export interface SaveMomentParams {
  id?: number;
  content: string;
  imageUrls: string[];
  status?: boolean;
}
