package backend

import (
	"github.com/gin-gonic/gin"
	"github.com/liu599/FileServer/src/controller"
	"github.com/liu599/FileServer/src/middleware"
)

// 加载后台路由（未启用函数）

func AssignRouter(engine *gin.Engine) {
	list :=[]string{"POST"}

	routerGroup := engine.Group("v1/backend")
	routerGroup.Use(middleware.TokenAuthMiddleware)

	for _, v := range list {

		// Token
		routerGroup.Handle(v,"/token.get", controller.GetToken)        // 创建或更新 Token
		routerGroup.Handle(v,"/token.auth", controller.AuthorizeToken) // 认证 Token 可用性

		// User
		routerGroup.Handle(v,"/user.create", controller.CreateUser)   // 创建用户
		routerGroup.Handle(v,"/user.delete", controller.DeleteUser)   // 删除用户

		// Tag
		routerGroup.Handle(v,"/tag.update", controller.UpdateTag) // 更新 TAG
		routerGroup.Handle(v,"/tag.delete", controller.DeleteTag) // 删除 TAG
		routerGroup.Handle(v,"/tags.get", controller.FetchAllTags) // 获取 TAG 列表
		routerGroup.Handle(v,"/tags.post", controller.FetchTag)   // 获取 TAG

		// TAG系统
		routerGroup.Handle(v,"/tagfile.delete")                                       // 删除文件
		routerGroup.Handle(v,"/tagfiles.add", controller.AddTagFile)                  // 新建文件
		routerGroup.Handle(v,"/tag.filelist", controller.FetchFilesByTag)             // 获取 TAG 对应文件
		routerGroup.Handle(v,"/filelist.tag", controller.FetchTagsByFile)             // 获取文件对应 TAG
		routerGroup.Handle(v,"/aiminfile.handle", controller.PhysicalAddFile)         // 批量添加文件
		routerGroup.Handle(v,"/aiminfile.thumb", controller.GenThumbnailAndImageInfo) // 生成缩略图
	}
}

