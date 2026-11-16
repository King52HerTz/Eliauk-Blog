package models

import "time"

// GardenStatus 保存“今日庭院”的每日状态；按日期唯一，方便保留历史。
type GardenStatus struct {
	ID         uint      `gorm:"primaryKey;column:id" json:"id"`
	StatusDate time.Time `gorm:"column:status_date;type:date;uniqueIndex;not null" json:"statusDate"`
	Mood       string    `gorm:"column:mood;size:32;not null" json:"mood"`
	Weather    string    `gorm:"column:weather;size:32;not null" json:"weather"`
	Doing      string    `gorm:"column:doing;size:240;not null" json:"doing"`
	Music      string    `gorm:"column:music;size:120" json:"music"`
	Quote      string    `gorm:"column:quote;size:400;not null" json:"quote"`
	Published  bool      `gorm:"column:published;default:true;index" json:"published"`
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`
	UpdateTime time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`
}

func (GardenStatus) TableName() string {
	return "garden_status"
}

// GardenVisibility 控制整个庭院是否公开，独立于每条记录的发布状态。
type GardenVisibility struct {
	ID      uint `gorm:"primaryKey;autoIncrement:false"`
	Visible bool `gorm:"not null"`
}

func (GardenVisibility) TableName() string {
	return "garden_visibility"
}
