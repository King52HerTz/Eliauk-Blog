// Package utils 邮件工具
package utils

import (
	"crypto/rand"
	"crypto/tls"
	"fmt"
	"html"
	"math/big"
	"my-blog-go/config"
	"strconv"

	"gopkg.in/gomail.v2"
)

// ==================== 邮件模板类型 ====================

// EmailType 邮件类型
type EmailType int

const (
	EmailTypeVerification EmailType = iota // 验证码邮件
	EmailTypeComment                       // 评论通知邮件
	EmailTypeApprove                       // 审核通知邮件
)

// ==================== 公共函数 ====================

// GenerateCode 生成6位随机验证码
func GenerateCode() string {
	const charset = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	code := make([]byte, 6)
	for i := range code {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		code[i] = charset[n.Int64()]
	}
	return string(code)
}

// SendVerificationCode 发送验证码邮件
func SendVerificationCode(toAddress, code string) error {
	content := buildEmailContent(EmailTypeVerification, map[string]string{
		"code": code,
	})
	siteName := config.AppConfig.SiteName
	if siteName == "" {
		siteName = "Eliauk 's Blog"
	}
	return sendEmail(toAddress, siteName+"｜邮箱验证码", content)
}

// SendCommentNotification 发送评论通知邮件
func SendCommentNotification(toAddress, comment, name string) error {
	content := buildEmailContent(EmailTypeComment, map[string]string{
		"name":    name,
		"comment": comment,
	})
	return sendEmail(toAddress, "评论通知", content)
}

// SendApproveNotification 发送审核通知邮件
func SendApproveNotification(toAddress, comment, name string) error {
	content := buildEmailContent(EmailTypeApprove, map[string]string{
		"name":    name,
		"comment": comment,
	})
	return sendEmail(toAddress, "文章审核", content)
}

// ==================== 内部函数 ====================

// sendEmail 发送邮件（核心函数）
func sendEmail(toAddress, subject, htmlContent string) error {
	cfg := config.AppConfig

	m := gomail.NewMessage()
	displayName := cfg.SiteName
	if displayName == "" {
		displayName = "Eliauk 's Blog"
	}
	m.SetAddressHeader("From", cfg.EmailFrom, displayName)
	m.SetHeader("To", toAddress)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", htmlContent)

	port, _ := strconv.Atoi(cfg.EmailSMTPPort)
	d := gomail.NewDialer(cfg.EmailSMTPHost, port, cfg.EmailFrom, cfg.EmailPassword)
	d.TLSConfig = &tls.Config{
		ServerName: cfg.EmailSMTPHost,
	}

	return d.DialAndSend(m)
}

// buildEmailContent 构建邮件HTML内容
func buildEmailContent(emailType EmailType, data map[string]string) string {
	cfg := config.AppConfig
	siteName := cfg.SiteName
	if siteName == "" {
		siteName = "Eliauk 's Blog"
	}
	siteName = html.EscapeString(siteName)
	wechat := html.EscapeString(cfg.BossWechat)
	escaped := make(map[string]string, len(data))
	for key, value := range data {
		escaped[key] = html.EscapeString(value)
	}
	data = escaped

	// 邮件头部模板（头部图片从配置读取）
	headerImageStyle := ""
	if cfg.EmailHeaderImage != "" {
		headerImageStyle = fmt.Sprintf(` background-image: url('%s'); background-size: cover;`, html.EscapeString(cfg.EmailHeaderImage))
	}
	header := fmt.Sprintf(`<div style="margin:0;background:#f1f6f0;padding:32px 16px;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI','Microsoft YaHei',sans-serif;color:#535d68">
  <div style="max-width:680px;margin:0 auto;background:#fffdf9;border:1px solid #d7e4d5;border-radius:18px;overflow:hidden;box-shadow:0 16px 40px rgba(94,72,78,.10)">
    <div style="height:64px;%s background-color:#e2efdf;background-position:center;border-bottom:1px solid #d7e4d5"></div>
    <div style="padding:24px 18px;overflow-wrap:anywhere;word-break:break-word">`, headerImageStyle)

	// 邮件尾部模板
	footer := `<div style="margin-top:28px;padding-top:18px;border-top:1px solid #d7e4d5;font-size:12px;line-height:1.8;color:#617367">本邮件由系统自动发送，请勿直接回复。如非本人操作，请忽略本邮件并注意账号安全。</div>
    </div>
  </div>
</div>`

	footerWithContact := fmt.Sprintf(`<div style="margin-top:28px;padding-top:18px;border-top:1px solid #d7e4d5;font-size:12px;line-height:1.8;color:#617367">本邮件由 %s 自动发送，请勿直接回复。如需帮助，请联系站长：%s。</div>
    </div>
  </div>
</div>`, siteName, wechat)

	var body string

	switch emailType {
	case EmailTypeVerification:
		body = fmt.Sprintf(`
			<div style="font-size:13px;letter-spacing:2px;color:#42664b">%s</div>
			<h1 style="margin:10px 0 12px;font-size:26px;line-height:1.45;color:#505b66">邮箱身份验证</h1>
			<p style="margin:0;color:#526658;font-size:15px;line-height:1.9">您好，系统收到了一次需要验证邮箱的操作。请使用下方验证码完成身份验证：</p>
			<div style="margin:26px 0;padding:22px;text-align:center;border:1px solid #d7e4d5;border-radius:14px;background:linear-gradient(135deg,#f1f6f0,#f5f9fc)">
			  <div style="font-size:34px;font-weight:700;letter-spacing:9px;color:#355b40">%s</div>
			  <div style="margin-top:10px;font-size:12px;color:#617367">验证码 5 分钟内有效</div>
			</div>
			<p style="margin:0;color:#526658;font-size:14px;line-height:1.9">请勿将验证码告知他人。若本次操作并非由您发起，可直接忽略此邮件。</p>`, siteName, data["code"])
		return header + body + footer

	case EmailTypeComment:
		body = fmt.Sprintf(`
			<div style="margin: 10px auto 20px; text-align: center">
			  <div style="line-height: 32px; font-size: 22px; font-weight: bold; color: #000000">嘿！你在 %s 中收到一条新评论。</div>
			  <div style="font-size: 16px; font-weight: bold; color: #617367; margin-top: 21px">你收到来自 <span style="color: #356447">%s</span> 的评论</div>
			</div>
			<div style="box-sizing: border-box; width: 100%%; background: #f1f6f0; border-radius: 10px; padding: 18px">
			  <div>
				<div style="font-size: 18px; font-weight: bold; color: #356447">%s</div>
				<div style="margin-top: 6px; font-size: 16px; color: #000000">
				  <p>【%s】<span style="color: #356447">%s</span></p>
				</div>
			  </div>
      %s
    </div>`, siteName, data["name"], data["name"], siteName, data["comment"], buildViewButton())
		return header + body + footerWithContact

	case EmailTypeApprove:
		body = fmt.Sprintf(`
			<div style="margin: 10px auto 20px; text-align: center">
			  <div style="line-height: 32px; font-size: 22px; font-weight: bold; color: #000000">嘿！你在 %s 中收到一条文章待审核通知。</div>
			  <div style="font-size: 16px; font-weight: bold; color: #617367; margin-top: 21px"><span style="color: #356447">%s</span> 的文章需要你审核</div>
			</div>
			<div style="box-sizing: border-box; width: 100%%; background: #f1f6f0; border-radius: 10px; padding: 18px">
			  <div>
				<div style="font-size: 18px; font-weight: bold; color: #356447">%s</div>
				<div style="margin-top: 6px; font-size: 16px; color: #000000">
				  <p>【%s】<span style="color: #356447">%s</span></p>
				</div>
			  </div>
      %s
    </div>`, siteName, data["name"], data["name"], siteName, data["comment"], buildViewButton())
		return header + body + footerWithContact
	}

	return ""
}

// buildViewButton 构建"查看详情"按钮（链接地址从配置读取）
func buildViewButton() string {
	siteURL := config.AppConfig.SiteURL
	return fmt.Sprintf(`<a style="width: 150px; height: 38px; background: #e2efdf; border-radius: 32px; display: block; text-align: center; line-height: 38px; text-decoration: none; margin: 40px auto 0" href="%s" target="_blank" rel="noopener">
				<span style="color: #356447">查看详情</span>
  </a>`, html.EscapeString(siteURL))
}
