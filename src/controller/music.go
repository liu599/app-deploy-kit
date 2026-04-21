package controller

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/liu599/FileServer/src/common"

	"github.com/gin-gonic/gin"
	"github.com/liu599/FileServer/src/data"
	"github.com/liu599/FileServer/src/e"
	"github.com/liu599/FileServer/src/model"
)

func MusicList(c *gin.Context) {
	musicfiles, err := model.FetchMusicList()
	if err != nil {
		c.String(http.StatusInternalServerError, fmt.Sprintf("Code: %v, Error: %s", e.ERROR_NOT_EXIST_FILETYPE, e.GetMsg(e.ERROR_NOT_EXIST_FILETYPE)))
		return
	}
	common.Respond(c, http.StatusOK, map[string]interface{}{
		"data": musicfiles,
	})
}

func SpMusic(c *gin.Context) {
	nn, _ := strconv.Atoi(c.PostForm("MusicNo"))
	musicSearch := data.Nekomusic{
		Lid:      nn,
		SongId:   c.PostForm("SongId"),
		SongName: c.PostForm("SongName"),
		AlbumId:  c.PostForm("AlbumId"),
		Composer: c.PostForm("Composer"),
		Arranger: c.PostForm("Arranger"),
		Artist:   c.PostForm("Artist"),
		Lrc:      c.PostForm("Lrc"),
	}
	musicItem, err := model.FetchMusic(musicSearch)
	if err != nil {
		c.String(http.StatusBadRequest, fmt.Sprintf("Code: %v, Error: %s", e.ERROR_EXIST_TAG, err.Error()))
		return
	}
	common.Respond(c, http.StatusOK, map[string]interface{}{
		"data": musicItem,
	})
}

func CreateMusicItem(c *gin.Context) {
	var mm data.Nekomusic
	err := c.BindJSON(&mm)
	if err != nil {
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Code:    err.Error(),
			Message: e.GetMsg(e.ERROR_EXIST_TAG),
		})
		return
	} else {
		err = model.CreateMusicItem(mm)
		if err != nil {
			common.RespondError(c, http.StatusBadRequest, data.Error{
				Code:    err.Error(),
				Message: e.GetMsg(e.ERROR_EXIST_TAG),
			})
			return
		}
	}
	common.Respond(c, http.StatusOK, nil)
}
