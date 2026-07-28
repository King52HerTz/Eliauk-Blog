package models

import "time"

type Moment struct {
	ID           uint      `gorm:"primaryKey;column:id" json:"id"`
	UserID       uint      `gorm:"column:user_id;index;not null" json:"userId"`
	Content      string    `gorm:"column:content;type:text;not null" json:"content"`
	ImageURLs    string    `gorm:"column:image_urls;type:longtext" json:"imageUrls"`
	Status       bool      `gorm:"column:status;default:true;index" json:"status"`
	LikeCount    int       `gorm:"column:like_count;default:0" json:"likeCount"`
	CommentCount int       `gorm:"column:comment_count;default:0" json:"commentCount"`
	CreateTime   time.Time `gorm:"column:create_time;autoCreateTime;index" json:"createTime"`
	UpdateTime   time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`
}

func (Moment) TableName() string { return "moment" }

type MomentLike struct {
	ID         uint      `gorm:"primaryKey;column:id" json:"id"`
	MomentID   uint      `gorm:"column:moment_id;not null;uniqueIndex:idx_moment_user" json:"momentId"`
	UserID     uint      `gorm:"column:user_id;not null;uniqueIndex:idx_moment_user" json:"userId"`
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`
}

func (MomentLike) TableName() string { return "moment_like" }

type MomentComment struct {
	ID         uint      `gorm:"primaryKey;column:id" json:"id"`
	MomentID   uint      `gorm:"column:moment_id;not null;index" json:"momentId"`
	UserID     uint      `gorm:"column:user_id;not null;index" json:"userId"`
	Content    string    `gorm:"column:content;size:1000;not null" json:"content"`
	Status     bool      `gorm:"column:status;default:true;index" json:"status"`
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime;index" json:"createTime"`
}

func (MomentComment) TableName() string { return "moment_comment" }
