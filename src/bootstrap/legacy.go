package bootstrap

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/liu599/FileServer/src/controller"
	"github.com/liu599/FileServer/src/middleware"
	"github.com/liu599/FileServer/src/setting"
)

func RegisterLegacyRoutes(engine *gin.Engine) {
	sysFilePath := setting.FileRoot
	engine.Static("/files", sysFilePath)
	engine.StaticFS("/nhfiles", http.Dir(sysFilePath))
	engine.GET("/nekofile/:fileid/*size", controller.StaticFile)

	engine.GET("/filelist", controller.FileList)
	engine.POST("/filelist", controller.FileList)
	engine.POST("/nekofile", controller.SpFile)

	engine.GET("/ecs-music", controller.MusicList)
	engine.POST("/ecs-music", controller.SpMusic)
	engine.POST("/ecs-music-create", controller.CreateMusicItem)

	engine.POST("/token.get", controller.GetToken)
	engine.POST("/token.auth", controller.AuthorizeToken)
	engine.GET("/tags.get", controller.FetchAllTags)
	engine.POST("/tag.filelist", controller.FetchFilesByTag)
	engine.POST("/filelist.tag", controller.FetchTagsByFile)
	engine.POST("/aiminfile.thumb", controller.GenThumbnailAndImageInfo)

	protected := engine.Group("")
	protected.Use(middleware.TokenAuthMiddleware)
	protected.POST("/upload", controller.Upload)
	protected.POST("/fix", controller.Fix)
	protected.POST("/user.create", controller.CreateUser)
	protected.POST("/user.delete", controller.DeleteUser)
	protected.POST("/tag.update", controller.UpdateTag)
	protected.POST("/tag.delete", controller.DeleteTag)
	protected.POST("/tags.post", controller.FetchTag)
	protected.POST("/tagfile.delete")
	protected.POST("/tagfiles.add", controller.AddTagFile)
	protected.POST("/aiminfile.handle", controller.PhysicalAddFile)
}
