package accesscontrol

import (
	"bytes"
	_ "embed"
	"html/template"
	"net/http"
	"strings"

	"nas-go/api/internal/config"
	"nas-go/api/pkg/i18n"

	"github.com/gin-gonic/gin"
)

const defaultPageLanguage = "en-US"

//go:embed blocked_page.html.tmpl
var blockedPageSource string

var blockedPageTemplate = template.Must(template.New("blocked_page").Parse(blockedPageSource))

type blockedPageView struct {
	Language string
	Title    string
	Message  string
	IPLabel  string
	IP       string
	Hint     string
}

func respondAccessBlocked(c *gin.Context, ip string) {
	if isBrowserNavigation(c.Request) {
		if page, err := renderBlockedPage(ip); err == nil {
			c.Header("Cache-Control", "no-store")
			c.Data(http.StatusForbidden, "text/html; charset=utf-8", page)
			c.Abort()
			return
		}
	}
	c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
		"error": i18n.Translate("ERROR_IP_NOT_ALLOWED", ip),
		"ip":    ip,
	})
}

func isBrowserNavigation(request *http.Request) bool {
	if !strings.Contains(request.Header.Get("Accept"), "text/html") {
		return false
	}
	path := request.URL.Path
	return !hasPathPrefix(path, "/api") && !hasPathPrefix(path, "/dav")
}

func hasPathPrefix(path string, prefix string) bool {
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

func renderBlockedPage(ip string) ([]byte, error) {
	view := blockedPageView{
		Language: pageLanguage(),
		Title:    i18n.GetMessage("ACCESS_BLOCKED_PAGE_TITLE"),
		Message:  i18n.GetMessage("ACCESS_BLOCKED_PAGE_MESSAGE"),
		IPLabel:  i18n.GetMessage("ACCESS_BLOCKED_PAGE_IP_LABEL"),
		IP:       ip,
		Hint:     i18n.GetMessage("ACCESS_BLOCKED_PAGE_HINT"),
	}
	var page bytes.Buffer
	if err := blockedPageTemplate.Execute(&page, view); err != nil {
		return nil, err
	}
	return page.Bytes(), nil
}

func pageLanguage() string {
	if config.AppConfig.Lang == "" {
		return defaultPageLanguage
	}
	return config.AppConfig.Lang
}
