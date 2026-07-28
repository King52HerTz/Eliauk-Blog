package handlers

import (
	"encoding/json"
	"my-blog-go/config"
	"my-blog-go/models"
	"my-blog-go/response"
	"my-blog-go/utils"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MomentListRequest struct {
	Current int `json:"current"`
	Size    int `json:"size"`
}

type SaveMomentRequest struct {
	ID        uint     `json:"id"`
	Content   string   `json:"content"`
	ImageURLs []string `json:"imageUrls"`
	Status    *bool    `json:"status"`
}

type MomentIDRequest struct {
	ID uint `json:"id" binding:"required"`
}

type MomentCommentRequest struct {
	MomentID uint   `json:"momentId" binding:"required"`
	Content  string `json:"content" binding:"required"`
}

func ListMoments(c *gin.Context) {
	listMoments(c, false)
}

func ListAdminMoments(c *gin.Context) {
	listMoments(c, true)
}

func listMoments(c *gin.Context, admin bool) {
	var req MomentListRequest
	c.ShouldBindJSON(&req)
	query := config.DB.Model(&models.Moment{})
	if !admin {
		query = query.Where("status = ?", true)
	}
	var total int64
	query.Count(&total)
	current, size, offset := normalizePagination(req.Current, req.Size)
	var moments []models.Moment
	query.Order("create_time DESC").Offset(offset).Limit(size).Find(&moments)

	currentUserID := uint(0)
	if clientValue, exists := c.Get("client"); exists {
		currentUserID = clientValue.(*models.Client).UserID
	}
	data := make([]map[string]interface{}, 0, len(moments))
	for _, moment := range moments {
		data = append(data, buildMomentData(moment, currentUserID))
	}
	response.SuccessPage(c, data, total, current, size)
}

func SaveMoment(c *gin.Context) {
	var req SaveMomentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Failure(c, "参数错误: "+err.Error())
		return
	}
	content := strings.TrimSpace(utils.SanitizeString(req.Content))
	if content == "" && len(req.ImageURLs) == 0 {
		response.Failure(c, "文字和图片至少填写一项")
		return
	}
	if len([]rune(content)) > 2000 || len(req.ImageURLs) > 9 {
		response.Failure(c, "说说最多 2000 字、9 张图片")
		return
	}
	images, _ := json.Marshal(req.ImageURLs)
	status := true
	if req.Status != nil {
		status = *req.Status
	}
	clientValue, _ := c.Get("client")
	client := clientValue.(*models.Client)

	if req.ID > 0 {
		result := config.DB.Model(&models.Moment{}).Where("id = ?", req.ID).Updates(map[string]interface{}{
			"content": content, "image_urls": string(images), "status": status,
		})
		if result.Error != nil || result.RowsAffected == 0 {
			response.Failure(c, "说说更新失败")
			return
		}
		var updated models.Moment
		config.DB.First(&updated, req.ID)
		response.Success(c, buildMomentData(updated, client.UserID))
		return
	}

	moment := models.Moment{UserID: client.UserID, Content: content, ImageURLs: string(images), Status: status}
	if err := config.DB.Create(&moment).Error; err != nil {
		response.Failure(c, "说说发布失败")
		return
	}
	response.Success(c, buildMomentData(moment, client.UserID))
}

func DeleteMoment(c *gin.Context) {
	var req MomentIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Failure(c, "参数错误")
		return
	}
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("moment_id = ?", req.ID).Delete(&models.MomentLike{}).Error; err != nil {
			return err
		}
		if err := tx.Where("moment_id = ?", req.ID).Delete(&models.MomentComment{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.Moment{}, req.ID).Error
	})
	if err != nil {
		response.Failure(c, "删除失败")
		return
	}
	response.SuccessMessage(c, "说说已删除")
}

func ToggleMomentLike(c *gin.Context) {
	var req MomentIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Failure(c, "参数错误")
		return
	}
	clientValue, _ := c.Get("client")
	client := clientValue.(*models.Client)
	liked := false
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		var existing models.MomentLike
		err := tx.Where("moment_id = ? AND user_id = ?", req.ID, client.UserID).First(&existing).Error
		if err == nil {
			if err := tx.Delete(&existing).Error; err != nil {
				return err
			}
			return tx.Model(&models.Moment{}).Where("id = ? AND like_count > 0", req.ID).
				UpdateColumn("like_count", gorm.Expr("like_count - 1")).Error
		}
		if err != gorm.ErrRecordNotFound {
			return err
		}
		liked = true
		if err := tx.Create(&models.MomentLike{MomentID: req.ID, UserID: client.UserID}).Error; err != nil {
			return err
		}
		return tx.Model(&models.Moment{}).Where("id = ?", req.ID).
			UpdateColumn("like_count", gorm.Expr("like_count + 1")).Error
	})
	if err != nil {
		response.Failure(c, "点赞操作失败")
		return
	}
	var moment models.Moment
	config.DB.First(&moment, req.ID)
	response.Success(c, map[string]interface{}{"liked": liked, "likeCount": moment.LikeCount, "likers": buildMomentLikers(req.ID)})
}

func ListMomentComments(c *gin.Context) {
	var req struct {
		MomentID uint `json:"momentId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Failure(c, "参数错误")
		return
	}
	var comments []models.MomentComment
	config.DB.Where("moment_id = ? AND status = ?", req.MomentID, true).Order("create_time ASC").Find(&comments)
	data := make([]map[string]interface{}, 0, len(comments))
	for _, item := range comments {
		data = append(data, buildMomentCommentData(item))
	}
	response.Success(c, data)
}

func AddMomentComment(c *gin.Context) {
	var req MomentCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Failure(c, "参数错误")
		return
	}
	content := strings.TrimSpace(utils.SanitizeString(req.Content))
	if content == "" || len([]rune(content)) > 500 {
		response.Failure(c, "评论应为 1 到 500 字")
		return
	}
	if err := utils.CheckProhibitedWords(content); err != nil {
		response.Failure(c, err.Error())
		return
	}
	clientValue, _ := c.Get("client")
	client := clientValue.(*models.Client)
	comment := models.MomentComment{MomentID: req.MomentID, UserID: client.UserID, Content: content, Status: true}
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&comment).Error; err != nil {
			return err
		}
		return tx.Model(&models.Moment{}).Where("id = ?", req.MomentID).
			UpdateColumn("comment_count", gorm.Expr("comment_count + 1")).Error
	})
	if err != nil {
		response.Failure(c, "评论发布失败")
		return
	}
	response.Success(c, buildMomentCommentData(comment))
}

func DeleteMomentComment(c *gin.Context) {
	var req MomentIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Failure(c, "参数错误")
		return
	}
	clientValue, _ := c.Get("client")
	client := clientValue.(*models.Client)
	var comment models.MomentComment
	if err := config.DB.First(&comment, req.ID).Error; err != nil {
		response.Failure(c, "评论不存在")
		return
	}
	if !client.IsAdmin() && comment.UserID != client.UserID {
		response.Forbidden(c, "无权删除这条评论")
		return
	}
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&comment).Error; err != nil {
			return err
		}
		return tx.Model(&models.Moment{}).Where("id = ? AND comment_count > 0", comment.MomentID).
			UpdateColumn("comment_count", gorm.Expr("comment_count - 1")).Error
	})
	if err != nil {
		response.Failure(c, "删除失败")
		return
	}
	response.SuccessMessage(c, "评论已删除")
}

func buildMomentData(moment models.Moment, currentUserID uint) map[string]interface{} {
	var images []string
	_ = json.Unmarshal([]byte(moment.ImageURLs), &images)
	var author models.Client
	config.DB.First(&author, "user_id = ?", moment.UserID)
	liked := false
	if currentUserID > 0 {
		var count int64
		config.DB.Model(&models.MomentLike{}).Where("moment_id = ? AND user_id = ?", moment.ID, currentUserID).Count(&count)
		liked = count > 0
	}
	return map[string]interface{}{
		"id": moment.ID, "userId": moment.UserID, "username": author.Username, "avatar": author.Avatar,
		"content": moment.Content, "imageUrls": images, "status": moment.Status,
		"likeCount": moment.LikeCount, "commentCount": moment.CommentCount, "liked": liked, "likers": buildMomentLikers(moment.ID),
		"createTime": moment.CreateTime, "updateTime": moment.UpdateTime,
	}
}

func buildMomentLikers(momentID uint) []map[string]interface{} {
	type likerRow struct {
		UserID   uint
		Username string
	}
	var rows []likerRow
	config.DB.Table("moment_like").
		Select("moment_like.user_id, user.username").
		Joins("LEFT JOIN user ON user.user_id = moment_like.user_id").
		Where("moment_like.moment_id = ?", momentID).
		Order("moment_like.create_time ASC").
		Scan(&rows)
	likers := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		likers = append(likers, map[string]interface{}{"userId": row.UserID, "username": row.Username})
	}
	return likers
}

func buildMomentCommentData(item models.MomentComment) map[string]interface{} {
	var author models.Client
	config.DB.First(&author, "user_id = ?", item.UserID)
	return map[string]interface{}{
		"id": item.ID, "momentId": item.MomentID, "userId": item.UserID,
		"username": author.Username, "avatar": author.Avatar, "content": item.Content, "createTime": item.CreateTime,
	}
}
