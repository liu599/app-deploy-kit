package controller

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/liu599/FileServer/src/common"
	"github.com/liu599/FileServer/src/data"
	"github.com/liu599/FileServer/src/e"
	"github.com/liu599/FileServer/src/model"
	"github.com/liu599/FileServer/src/setting"
	"github.com/liu599/FileServer/src/utils"
	"gopkg.in/mgo.v2/bson"
)

func AddTagFile(c *gin.Context) {
	list := make(map[string]interface{})
	tagList := c.PostForm("tags")
	relativePath := c.PostForm("relativePath")
	rootPath := setting.FileRoot
	fileRootPath := rootPath + relativePath
	err := os.MkdirAll(fileRootPath, 0777)
	if err != nil {
		common.RespondError(c, http.StatusInternalServerError, data.Error{
			Code:    err.Error(),
			Message: "Cannot create folder.", // FIXME: Move error to package e
		})
		return
	}

	form, err := c.MultipartForm()
	if err != nil {
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Code:    err.Error(),
			Message: "Get form err", // FIXME: Move error to package e
		})
		return
	}

	if len(form.File["file"]) == 0 {
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Code:    err.Error(),
			Message: "No file provided.", // FIXME: Move error to package e
		})
		return
	}
	file := form.File["file"][0]
	salt := bson.NewObjectId().Hex()
	filePhyUrl := rootPath + relativePath + GenFilePath(file.Filename, salt)
	if err := c.SaveUploadedFile(file, filePhyUrl); err != nil {
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Code:    err.Error(),
			Message: "Upload file err.", // FIXME: Move error to package e
		})
		return
	}
	md5st, err := utils.HashFileMd5(filePhyUrl)
	if err != nil {
		_ = deleteFile(filePhyUrl)
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Code:    err.Error(),
			Message: "Cannot generate file md5 err.", // FIXME: Move error to package e
		})
		return
	}

	var taglist []data.Tag
	err = json.Unmarshal([]byte(tagList), &taglist)
	if err != nil {
		_ = deleteFile(filePhyUrl)
		common.RespondError(c, http.StatusInternalServerError, data.Error{
			Code:    err.Error(),
			Message: e.GetMsg(e.ERROR_EXIST_TAG),
		})
		return
	}
	taglist = append(taglist, data.Tag{
		TagId:   "5e50152d58adfe5f36e095f5",
		TagLink: "aimin",
		TagName: "爱美",
	})
	var tagsss []*data.Tag
	for _, tagfile := range taglist {
		tmp, err := model.FetchTagMap(tagfile)
		if err != nil {
			common.RespondError(c, http.StatusInternalServerError, data.Error{
				Code:    err.Error(),
				Message: e.GetMsg(e.ERROR_EXIST_TAG),
			})
			return
		}
		tagsss = append(tagsss, &tmp)
	}
	aimifile := data.Aimifile{
		FileName:     file.Filename,
		FileId:       salt,
		HashId:       md5st,
		RelativePath: "/",
		Tags:         tagsss,
		// Tags:  []*data.Tag{
		//	&tagsp,
		//	&tagsp2,
		// },
	}
	err = model.CreateTagFile(aimifile)
	fmt.Println(err)
	if err != nil {
		common.RespondError(c, http.StatusInternalServerError, data.Error{
			Code:    err.Error(),
			Message: e.GetMsg(e.ERROR_EXIST_TAG),
		})
		return
	}
	list["file_name"] = []string{file.Filename}
	common.Respond(c, http.StatusOK, list)
}

func FetchFilesByTag(c *gin.Context) {
	tagid := c.PostForm("tagid")
	pager := data.Pager{
		Pagenum:  c.PostForm("pagenum"),
		Pagesize: c.PostForm("pagesize"),
	}
	result := model.FetchAimiFileListByTag(map[string]interface{}{
		"tag_id": tagid,
	}, &pager)
	common.Respond(c, http.StatusOK, map[string]interface{}{
		"data":  result,
		"pager": pager,
	})
}

func FetchTagsByFile(c *gin.Context) {
	fileid := c.PostForm("fileid")
	pager := data.Pager{
		Pagenum:  c.PostForm("pagenum"),
		Pagesize: c.PostForm("pagesize"),
	}
	result := model.FetchTagsbyAimiFile(map[string]interface{}{
		"file_id": fileid,
	}, &pager)
	common.Respond(c, http.StatusOK, map[string]interface{}{
		"data":  result,
		"pager": pager,
	})
}

func PhysicalAddFile(c *gin.Context) {
	if err := model.AddPathToDatabase(c.PostForm("userpath"), c.PostForm("filetype")); err != nil {
		common.RespondError(c, http.StatusInternalServerError, data.Error{
			Code:    err.Error(),
			Message: e.GetMsg(e.ERROR_EXIST_TAG),
		})
		return
	}
	common.Respond(c, http.StatusOK, map[string]interface{}{})
}

func GenThumbnailAndImageInfo(c *gin.Context) {
	if err := model.GenThumbAndImageFile(c.PostForm("userpath"), c.PostForm("filetype")); err != nil {
		common.RespondError(c, http.StatusInternalServerError, data.Error{
			Code:    err.Error(),
			Message: e.GetMsg(e.ERROR_EXIST_TAG),
		})
		return
	}
	common.Respond(c, http.StatusOK, nil)
}
