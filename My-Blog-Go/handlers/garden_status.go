package handlers

import (
	"my-blog-go/config"
	"my-blog-go/models"
	"my-blog-go/response"
	"my-blog-go/utils"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type GardenStatusRequest struct {
	StatusDate string `json:"statusDate"`
}

type SaveGardenStatusRequest struct {
	StatusDate string `json:"statusDate" binding:"required"`
	Mood       string `json:"mood" binding:"required"`
	Weather    string `json:"weather" binding:"required"`
	Doing      string `json:"doing" binding:"required"`
	Music      string `json:"music"`
	Quote      string `json:"quote" binding:"required"`
	Published  *bool  `json:"published"`
}

const gardenVisibilityID = 1

func GetGardenVisibility(c *gin.Context) {
	var setting models.GardenVisibility
	err := config.DB.First(&setting, gardenVisibilityID).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		response.Failure(c, "读取庭院展示设置失败")
		return
	}
	response.Success(c, gin.H{"visible": setting.Visible})
}

func SaveGardenVisibility(c *gin.Context) {
	var req struct {
		Visible *bool `json:"visible" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Failure(c, "请指定是否展示今日庭院")
		return
	}
	setting := models.GardenVisibility{ID: gardenVisibilityID, Visible: *req.Visible}
	err := config.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"visible"}),
	}).Create(&setting).Error
	if err != nil {
		response.Failure(c, "保存庭院展示设置失败")
		return
	}
	response.Success(c, gin.H{"visible": setting.Visible})
}

// GetLatestGardenStatus 仅在庭院开启时返回最近一条已发布的庭院状态。
func GetLatestGardenStatus(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	var status models.GardenStatus
	visible := config.DB.Model(&models.GardenVisibility{}).
		Select("id").Where("id = ? AND visible = ?", gardenVisibilityID, true)
	err := config.DB.Where("published = ? AND EXISTS (?)", true, visible).
		Order("status_date DESC, update_time DESC").
		First(&status).Error
	if err == gorm.ErrRecordNotFound {
		response.Success(c, nil)
		return
	}
	if err != nil {
		response.Failure(c, "今日庭院暂时无法打开")
		return
	}
	response.Success(c, status)
}

// GetAdminGardenStatus 按日期加载后台编辑数据，空日期默认为今天。
func GetAdminGardenStatus(c *gin.Context) {
	var req GardenStatusRequest
	_ = c.ShouldBindJSON(&req)
	statusDate, err := parseGardenDate(req.StatusDate)
	if err != nil {
		response.Failure(c, "日期格式应为 YYYY-MM-DD")
		return
	}

	var status models.GardenStatus
	err = config.DB.Where("status_date = ?", statusDate.Format("2006-01-02")).First(&status).Error
	if err == gorm.ErrRecordNotFound {
		response.Success(c, defaultGardenStatus(statusDate))
		return
	}
	if err != nil {
		response.Failure(c, "读取庭院状态失败")
		return
	}
	response.Success(c, status)
}

// SaveGardenStatus 新增或更新指定日期的庭院状态。
func SaveGardenStatus(c *gin.Context) {
	var req SaveGardenStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Failure(c, "请完整填写日期、心情、天气、正在做和今日一句")
		return
	}

	statusDate, err := parseGardenDate(req.StatusDate)
	if err != nil {
		response.Failure(c, "日期格式应为 YYYY-MM-DD")
		return
	}

	mood := cleanGardenText(req.Mood)
	weather := cleanGardenText(req.Weather)
	doing := cleanGardenText(req.Doing)
	music := cleanGardenText(req.Music)
	quote := cleanGardenText(req.Quote)
	if mood == "" || weather == "" || doing == "" || quote == "" {
		response.Failure(c, "心情、天气、正在做和今日一句不能为空")
		return
	}
	if len([]rune(mood)) > 32 || len([]rune(weather)) > 32 ||
		len([]rune(doing)) > 240 || len([]rune(music)) > 120 || len([]rune(quote)) > 400 {
		response.Failure(c, "内容长度超出限制")
		return
	}

	published := true
	if req.Published != nil {
		published = *req.Published
	}

	var status models.GardenStatus
	query := config.DB.Where("status_date = ?", statusDate.Format("2006-01-02")).First(&status)
	if query.Error != nil && query.Error != gorm.ErrRecordNotFound {
		response.Failure(c, "保存庭院状态失败")
		return
	}

	if query.Error == gorm.ErrRecordNotFound {
		status = models.GardenStatus{
			StatusDate: statusDate,
			Mood:       mood,
			Weather:    weather,
			Doing:      doing,
			Music:      music,
			Quote:      quote,
			Published:  published,
		}
		if err := config.DB.Create(&status).Error; err != nil {
			response.Failure(c, "保存庭院状态失败")
			return
		}
	} else {
		if err := config.DB.Model(&status).Updates(map[string]interface{}{
			"mood": mood, "weather": weather, "doing": doing,
			"music": music, "quote": quote, "published": published,
		}).Error; err != nil {
			response.Failure(c, "保存庭院状态失败")
			return
		}
		config.DB.First(&status, status.ID)
	}

	response.Success(c, status)
}

func parseGardenDate(value string) (time.Time, error) {
	if strings.TrimSpace(value) == "" {
		now := time.Now()
		value = now.Format("2006-01-02")
	}
	return time.ParseInLocation("2006-01-02", value, time.Local)
}

func cleanGardenText(value string) string {
	return strings.TrimSpace(utils.SanitizeString(value))
}

func defaultGardenStatus(statusDate time.Time) models.GardenStatus {
	return models.GardenStatus{
		StatusDate: statusDate,
		Mood:       "平静",
		Weather:    "夏日晴",
		Doing:      "整理博客，也在准备大三的暑假计划",
		Music:      "午后与风",
		Quote:      "慢一点也没关系，今天也在认真生活。",
		Published:  true,
	}
}
