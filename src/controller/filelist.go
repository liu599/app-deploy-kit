package controller

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/liu599/FileServer/src/common"
	"github.com/liu599/FileServer/src/utils"

	"github.com/gin-gonic/gin"
	"github.com/liu599/FileServer/src/data"
	"github.com/liu599/FileServer/src/e"
	"github.com/liu599/FileServer/src/model"
	"github.com/liu599/FileServer/src/setting"
)

func FileList(c *gin.Context) {
	filetype := c.PostForm("fileType")
	var validID = regexp.MustCompile(setting.ALLOWTYPE)
	if filetype != "" && !validID.MatchString(filetype) {
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Code:    strconv.Itoa(e.ERROR_NOT_EXIST_FILETYPE),
			Message: e.GetMsg(e.ERROR_NOT_EXIST_FILETYPE),
		})
		return
	}
	files, err := model.FetchFileList()
	var nekoFiles []data.Nekofile
	for _, file := range files {
		file = convertFile(file)
		file.Src = utils.GenSource(file.Relative_Path, file.FileId, "__", file.FileName)
		if filetype != "" {
			if filetype == file.Filetype {
				nekoFiles = append(nekoFiles, file)
			}
		} else {
			nekoFiles = append(nekoFiles, file)
		}
	}
	if err != nil {
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Code:    strconv.Itoa(e.INVALID_PARAMS),
			Message: e.GetMsg(e.INVALID_PARAMS),
		})
		return
	}
	list := make(map[string]interface{})
	list["data"] = nekoFiles
	common.Respond(c, http.StatusOK, list)
}

func SpFile(c *gin.Context) {
	var fileOriginal data.Nekofile
	nn, _ := strconv.Atoi(c.PostForm("FileNo"))
	fileOriginal.FileNo = nn
	fileOriginal.FileName = c.PostForm("fileName")
	fileOriginal.FileId = c.PostForm("fileId")
	fileOriginal.HashId = c.PostForm("hashId")
	fmt.Println(fileOriginal)
	// maps := make(map[string]interface{})
	// maps["file_no"], _ =strconv.Atoi(c.PostForm("FileNo"))
	// maps["file_name"] = c.PostForm("fileName")
	// maps["file_id"] = c.PostForm("fileId")
	// maps["hash_id"] = c.PostForm("hashId")
	// fmt.Println(maps)
	file, err := model.FetchFile(fileOriginal)
	file = convertFile(file)
	if err != nil {
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Code:    err.Error(),
			Message: e.GetMsg(e.ERROR_EXIST_TAG),
		})
		return
	}
	list := make(map[string]interface{})
	list["data"] = file
	common.Respond(c, http.StatusOK, list)
}

func convertFile(file data.Nekofile) data.Nekofile {
	fileType := strings.Split(file.FileName, ".")
	file.Filetype = strings.ToLower(fileType[len(fileType)-1])
	return file
}
