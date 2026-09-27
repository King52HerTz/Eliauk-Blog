package utils

import (
	"my-blog-go/config"
	"strings"
	"testing"
)

func TestEmailTemplatesEscapeContentAndFitNarrowScreens(t *testing.T) {
	previous := config.AppConfig
	defer func() { config.AppConfig = previous }()
	config.AppConfig = &config.Config{SiteURL: "https://example.com/?a=1&b=2"}
	for _, kind := range []EmailType{EmailTypeVerification, EmailTypeComment, EmailTypeApprove} {
		body := buildEmailContent(kind, map[string]string{"name": "<script>name</script>", "comment": "<img src=x>", "code": "<123>"})
		for _, forbidden := range []string{"<script>", "<img src=x>", "min-width:", "display: flex", "#f6dce2", "%!"} {
			if strings.Contains(body, forbidden) {
				t.Errorf("template %d contains %q", kind, forbidden)
			}
		}
		if !strings.Contains(body, "Eliauk &#39;s Blog") {
			t.Errorf("template %d is missing brand", kind)
		}
	}
}
