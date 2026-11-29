package controllers

import (
	"fmt"
	"os"
	"path/filepath"

	"gov-asset-pool/config"
	"gov-asset-pool/utils"

	"github.com/gin-gonic/gin"
)

// GetSystemInfo 获取系统信息（供前端展示品牌名称、logo、favicon、页脚）
func GetSystemInfo(c *gin.Context) {
	app := config.GlobalConfig.App

	name := app.Name
	if name == "" {
		name = app.Subtitle
	}
	if name == "" {
		name = "Base Admin"
	}

	// logo/favicon：文件名拼成静态路径；favicon 缺省回退 logo
	logo := staticURL(app.Logo)
	favicon := staticURL(app.Favicon)
	if favicon == "" {
		favicon = logo
	}

	utils.Success(c, gin.H{
		"name":            name,
		"subtitle":        app.Subtitle,
		"logo":            logo,
		"favicon":         favicon,
		"footer":          app.Footer,
		"login_bg":        staticURL(app.LoginBg),
		"login_bg_mobile": staticURL(app.LoginBgMobile),
	})
}

// staticURL 把配置里的文件名拼成静态资源路径；空文件名返回空串。
//
// 附带文件 mtime 作为版本指纹：前端 brandCacheKey 把 logo URL 编进品牌主题缓存键，
// 若同名文件被替换而 URL 不变，浏览器 HTTP 缓存与品牌主题缓存都会一直命中旧值，
// 表现为「换了 logo 却还是旧图、菜单还是旧品牌色」。URL 带指纹后两者同时失效。
// 文件不存在（生产环境 cwd 不在 backend/）时退回纯路径，行为与旧版一致。
func staticURL(file string) string {
	if file == "" {
		return ""
	}
	url := "/static/" + file
	// 与 router.go 的 r.Static("/static", "./static") 保持同一相对基准
	if info, err := os.Stat(filepath.Join("static", file)); err == nil {
		url = fmt.Sprintf("%s?v=%d", url, info.ModTime().Unix())
	}
	return url
}
