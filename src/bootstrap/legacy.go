package bootstrap

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/liu599/FileServer/src/controller"
	"github.com/liu599/FileServer/src/middleware"
	"github.com/liu599/FileServer/src/setting"
)

func RegisterLegacyRoutes(engine *gin.Engine) {
	engine.Use(middleware.TokenAuthMiddleware)

	sysFilePath := setting.FileRoot
	engine.Static("/files", sysFilePath)
	engine.StaticFS("/nhfiles", http.Dir(sysFilePath))
	engine.GET("/nekofile/:fileid/*size", controller.StaticFile)

	engine.GET("/filelist", controller.FileList)
	engine.POST("/filelist", controller.FileList)
	engine.POST("/nekofile", controller.SpFile)

	engine.POST("/upload", controller.Upload)
	engine.POST("/fix", controller.Fix)

	engine.GET("/ecs-music", controller.MusicList)
	engine.POST("/ecs-music", controller.SpMusic)
	engine.POST("/ecs-music-create", controller.CreateMusicItem)

	engine.POST("/token.get", controller.GetToken)
	engine.POST("/token.auth", controller.AuthorizeToken)
	engine.POST("/user.create", controller.CreateUser)
	engine.POST("/user.delete", controller.DeleteUser)

	engine.POST("/tag.update", controller.UpdateTag)
	engine.POST("/tag.delete", controller.DeleteTag)
	engine.GET("/tags.get", controller.FetchAllTags)
	engine.POST("/tags.post", controller.FetchTag)

	engine.POST("/tagfile.delete")
	engine.POST("/tagfiles.add", controller.AddTagFile)
	engine.POST("/tag.filelist", controller.FetchFilesByTag)
	engine.POST("/filelist.tag", controller.FetchTagsByFile)
	engine.POST("/aiminfile.handle", controller.PhysicalAddFile)
	engine.POST("/aiminfile.thumb", controller.GenThumbnailAndImageInfo)
}
