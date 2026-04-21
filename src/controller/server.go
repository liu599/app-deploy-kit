package controller

import (
	"fmt"
	"mime"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/liu599/FileServer/src/common"
	"github.com/liu599/FileServer/src/data"
	"github.com/liu599/FileServer/src/model"
	"github.com/liu599/FileServer/src/setting"
	"github.com/liu599/FileServer/src/utils"
	"gopkg.in/mgo.v2/bson"
)

// 文件上传

func GenFilePath(filename string, salt string) string {
	return strings.Join([]string{salt, filename}, "__")
}

func deleteFile(fileUrl string) error {
	return os.Remove(fileUrl)
}

func Upload(c *gin.Context) {
	var md5s []string
	var urls []string
	var relativePath string
	timestamp := time.Now().Unix()
	name := c.PostForm("name")
	email := c.PostForm("email")
	createTimestamp, _ := strconv.ParseInt(c.PostForm("createdAt"), 10, 64)
	relativePath = c.PostForm("relativePath")
	rootPath := setting.FileRoot
	fileRootPath := rootPath + relativePath
	fmt.Println(fileRootPath) // /a/b/c/d 或 \a\b\c\d
	// fmt.Println(fileRootPath[1:]) // /a/b/c/d 或 \a\b\c\d
	// 创建目录试试
	_ = os.MkdirAll(fileRootPath, 0777)
	// if err := os.MkdirAll(fileRootPath, 0777); err != nil {
	//	fmt.Println(err)
	// }
	// Multipart form
	form, err := c.MultipartForm()
	if err != nil {
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Code:    err.Error(),
			Message: "Get form error.", // FIXME: Move error to package e
		})
		return
	}
	file := form.File["file"][0]

	// for _, file := range files {
	salt := bson.NewObjectId().Hex()
	filePhyUrl := rootPath + relativePath + GenFilePath(file.Filename, salt)
	fmt.Println(filePhyUrl)
	if err := c.SaveUploadedFile(file, filePhyUrl); err != nil {
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Code:    err.Error(),
			Message: "Upload file error", // FIXME: Move error to package e
		})
		return
	}
	if md5st, err := utils.HashFileMd5(filePhyUrl); err != nil {
		_ = deleteFile(filePhyUrl)
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Code:    err.Error(),
			Message: "Cannot generate file md5 err", // FIXME: Move error to package e
		})
		return
	} else {
		if err = model.CreateFile(data.NekofileBasic{
			FileId:             salt,
			HashId:             md5st,
			FileName:           file.Filename,
			Relative_Path:      relativePath,
			Created_Timestamp:  createTimestamp,
			Modified_Timestamp: timestamp,
		}); err != nil {
			_ = deleteFile(filePhyUrl)
			common.RespondError(c, http.StatusBadRequest, data.Error{
				Code:    err.Error(),
				Message: "database error: cannot create file", // FIXME: Move error to package e
			})
			return
		}
		md5s = append(md5s, md5st)
		urls = append(urls, salt+"__"+file.Filename)
	}

	// }

	common.Respond(c, http.StatusOK, map[string]interface{}{
		"file_relative_path": relativePath,
		"file_salt":          salt,
		"file_true_path":     file.Filename,
		"file_md5":           md5s,
		"file_name":          urls,
		"success_message":    fmt.Sprintf("Uploaded successfully 1 file with fields name=%s and email=%s.", name, email),
	})
}

// 返回文件
func StaticFile(c *gin.Context) {
	file, err := model.FetchFile(data.Nekofile{
		NekofileBasic: data.NekofileBasic{
			FileId: c.Param("fileid"),
		},
	})
	if err != nil {
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Code:    err.Error(),
			Message: "Cannot find file, wrong id.", // FIXME: Move error to package e
		})
		return
	}
	physicalPath := setting.FileRoot + file.Src
	fileInfo, err := os.Stat(physicalPath)
	if err != nil {
		if os.IsNotExist(err) {
			// 兼容旧的文件格式
			kk2 := strings.Replace(file.Src, "__", "_", -1)
			physicalPath = setting.FileRoot + kk2
			fileInfo, err = os.Stat(physicalPath)
			if err != nil && os.IsNotExist(err) {
				common.RespondError(c, http.StatusNotFound, data.Error{
					Code:    err.Error(),
					Message: "Cannot find file, probably physical deleted.", // FIXME: Move error to package e
				})
				return
			}
		}
	}
	fmt.Println(physicalPath)
	mimetype := mime.TypeByExtension(path.Ext(physicalPath))
	// https://stackoverflow.com/questions/31638447/how-to-server-a-file-from-a-handler-in-golang
	c.Header("content-length", strconv.FormatInt(fileInfo.Size(), 10))
	c.Header("date", fileInfo.ModTime().String())
	c.Header("accept-ranges", "bytes")
	c.Header("content-type", mimetype)
	c.File(physicalPath)
}

// 将服务器根目录下某一文件夹写入数据库
func Fix(c *gin.Context) {
	userpath := c.PostForm("userpath")
	filetype := c.PostForm("filetype")
	err := model.FixPath(userpath, filetype)
	fmt.Println(err)
	if err != nil {
		common.RespondError(c, http.StatusInternalServerError, data.Error{
			Code:    err.Error(),
			Message: "Failed to fix path.", // FIXME: Move error to package e
		})
	} else {
		common.Respond(c, http.StatusOK, map[string]interface{}{
			"success": "true",
		})
	}
}
