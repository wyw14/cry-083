package http

import (
	stdhttp "net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

func mountStatic(router *gin.Engine, directory string) {
	info, err := os.Stat(directory)
	if err != nil || !info.IsDir() {
		return
	}
	assets := filepath.Join(directory, "assets")
	if assetInfo, assetErr := os.Stat(assets); assetErr == nil && assetInfo.IsDir() {
		router.StaticFS("/assets", stdhttp.Dir(assets))
	}
	router.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			respondError(c, stdhttp.StatusNotFound, "ROUTE_NOT_FOUND", "API route was not found", nil)
			return
		}
		c.File(filepath.Join(directory, "index.html"))
	})
}
