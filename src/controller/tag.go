package controller

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/liu599/FileServer/src/common"
	"github.com/liu599/FileServer/src/data"
	"github.com/liu599/FileServer/src/e"
	"github.com/liu599/FileServer/src/model"
	"gopkg.in/mgo.v2/bson"
)

func DeleteTag(c *gin.Context) {
	tagId := c.PostForm("tagid")
	tagLink := c.PostForm("taglink")
	tagName := c.PostForm("tagname")
	if tagId == "" {
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Code:    "缺少参数Tagid",
			Message: e.GetMsg(e.ERROR_NOT_EXIST_TAG),
		})
		return
	}

	if err := model.DeleteTag(data.Tag{TagId: tagId, TagLink: tagLink, TagName: tagName}); err != nil {
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Code:    err.Error(),
			Message: e.GetMsg(e.ERROR_NOT_EXIST_TAG),
		})
		return
	}

	common.Respond(c, http.StatusOK)
}

func UpdateTag(c *gin.Context) {
	tagId := c.PostForm("tagid")
	tagLink := strings.ToLower(c.PostForm("taglink"))
	tagName := c.PostForm("tagname")
	var tagOperation func(data.Tag) error

	if tagId == "" {
		tagOperation = model.CreateTag
		tagId = bson.NewObjectId().Hex()
	} else {
		tagOperation = model.UpdateTag
	}

	if err := tagOperation(data.Tag{TagId: tagId, TagLink: tagLink, TagName: tagName}); err != nil {
		common.RespondError(c, http.StatusBadRequest, data.Error{
			Code:    err.Error(),
			Message: e.GetMsg(e.ERROR_NOT_EXIST_TAG),
		})
		return
	}

	common.Respond(c, http.StatusOK)
}

func FetchAllTags(c *gin.Context) {
	// TODO: Recheck whether error handle is necessary here
	tags, _ := model.FetchTagList()
	common.Respond(c, http.StatusOK, map[string]interface{}{
		"data": tags,
	})
}

func FetchTag(c *gin.Context) {
	// TODO: Recheck whether error handle is necessary here
	tag, _ := model.FetchTag(data.Tag{
		TagId:   c.PostForm("tid"),
		TagName: c.PostForm("tagname"),
	})
	common.Respond(c, http.StatusOK, map[string]interface{}{
		"data": tag,
	})
}
