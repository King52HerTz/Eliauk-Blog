// Package handlers 图片上传相关接口处理
package handlers

import (
	"my-blog-go/config"
	"my-blog-go/middleware"
	"my-blog-go/models"
	"my-blog-go/response"
	"my-blog-go/utils"

	"github.com/gin-gonic/gin"
)

// UploadImage 上传图片到七牛云
// @Summary 上传图片
// @Description 将图片上传到七牛云并返回访问URL
// 注意：此接口需要使用表单上传，包含 image、folder 字段
func UploadImage(c *gin.Context) {
	// 从 JWT Token 获取当前登录用户
	currentUser, exists := middleware.GetCurrentClient(c)
	if !exists {
		response.Failure(c, "未登录")
		return
	}

	// 获取上传的文件
	file, fileHeader, err := c.Request.FormFile("image")
	if err != nil {
		response.Failure(c, "获取上传文件失败: "+err.Error())
		return
	}
	defer file.Close()

	// 获取文件夹参数
	folder := c.PostForm("folder")
	if folder == "" {
		folder = "images"
	}

	// 获取当前用户的七牛云配置
	client, err := getUserClient(currentUser.UserID)
	if err != nil {
		response.Failure(c, "用户不存在")
		return
	}

	// 普通用户不应被要求配置对象存储密钥；未配置时安全地复用站长的存储配置。
	if !hasQiniuConfig(client) {
		var siteOwner models.Client
		err = config.DB.Where("user_type <= ? AND user_status = ? AND deleted = ?", models.UserTypeAdmin, true, false).
			Where("qiniu_access_key IS NOT NULL AND qiniu_access_key != ''").
			Where("qiniu_secret_key IS NOT NULL AND qiniu_secret_key != ''").
			Where("qiniu_bucket_name IS NOT NULL AND qiniu_bucket_name != ''").
			Where("qiniu_domain IS NOT NULL AND qiniu_domain != ''").
			Order("user_type ASC").First(&siteOwner).Error
		if err != nil {
			response.Failure(c, "站点图片存储尚未配置，请联系站长")
			return
		}
		client = &siteOwner
	}

	// 构建七牛云配置
	qiniuCfg := utils.QiniuConfig{
		AccessKey:  *client.QiniuAccessKey,
		SecretKey:  *client.QiniuSecretKey,
		BucketName: *client.QiniuBucketName,
		Domain:     *client.QiniuDomain,
	}

	// 上传到七牛云
	imageURL, err := utils.UploadToQiniu(file, fileHeader, qiniuCfg, folder)
	if err != nil {
		response.Failure(c, "上传失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{"url": imageURL})
}

func hasQiniuConfig(client *models.Client) bool {
	return client != nil && client.QiniuAccessKey != nil && *client.QiniuAccessKey != "" &&
		client.QiniuSecretKey != nil && *client.QiniuSecretKey != "" &&
		client.QiniuBucketName != nil && *client.QiniuBucketName != "" &&
		client.QiniuDomain != nil && *client.QiniuDomain != ""
}
