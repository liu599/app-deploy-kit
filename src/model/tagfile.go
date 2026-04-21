package model

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/liu599/FileServer/src/data"
	"github.com/liu599/FileServer/src/setting"
	"github.com/liu599/FileServer/src/utils"
	"gopkg.in/mgo.v2/bson"
)

// 多对多关系
func CreateTagFile(aimifile data.Aimifile) error {
	var atest data.Aimifile
	_, atest = FetchAimiFile(map[string]interface{}{
		"hash_id": aimifile.HashId,
	})

	if atest.Model.ID != 0 {
		return errors.New("FILE ALREADY EXISTS")
	}

	err := db.Create(&aimifile).Error
	if err != nil {
		return err
	}
	return nil
}

func FetchAimiFile(aimiMap map[string]interface{}) (error, data.Aimifile) {
	var file data.Aimifile
	err := db.Where(aimiMap).Find(&file).Error
	if err != nil {
		return err, file
	}
	return nil, file
}

func FetchAimiFileListByTag(tagMap map[string]interface{}, pager *data.Pager) []data.Aimifile {
	var aimifile []data.Aimifile
	var tag data.Tag
	pagesize, _ := strconv.Atoi(pager.Pagesize)
	pagenumber, _ := strconv.Atoi(pager.Pagenum)
	spoint := pagesize * (pagenumber - 1)
	db.Where(tagMap).Find(&tag)
	db.Model(&tag).Association("Aimifiles").Find(&aimifile)
	pager.Total = strconv.Itoa(len(aimifile))
	if spoint >= len(aimifile) {
		return []data.Aimifile{}
	}
	end := spoint + pagesize
	if end > len(aimifile) {
		end = len(aimifile)
	}
	result := aimifile[spoint:end]
	for i := range result {
		db.Preload("Tags").First(&result[i], result[i].ID)
	}
	return result
}

func FetchTagsbyAimiFile(aimifileMap map[string]interface{}, pager *data.Pager) []data.Tag {
	var tag []data.Tag
	// var tagAll []data.Aimifile
	pagesize, _ := strconv.Atoi(pager.Pagesize)
	pagenumber, _ := strconv.Atoi(pager.Pagenum)
	spoint := pagesize * (pagenumber - 1)
	var aimifile data.Aimifile
	db.Where(aimifileMap).Find(&aimifile)
	db.Model(&aimifile).Association("Tags").Find(&tag)
	pager.Total = strconv.Itoa(len(tag))
	if spoint >= len(tag) {
		return []data.Tag{}
	}
	end := spoint + pagesize
	if end > len(tag) {
		end = len(tag)
	}
	return tag[spoint:end]
}

func AddPathToDatabase(userpath, filetype string) error {
	if setting.FileRoot == userpath {
		return errors.New("User path is not right. Shall not be the same as root path.")
	}

	if re := strings.Split(userpath, setting.FileRoot); len(re) == 1 {
		return errors.New("User path is not right. Shall be under root path.")
	}
	xfiles, err := utils.GetAllFiles(userpath, filetype)
	if err != nil {
		return err
	}
	var md5st string
	for _, file := range xfiles {
		salt := bson.NewObjectId().Hex()
		tmp := strings.Split(file, "||")
		tmp1 := strings.Split(tmp[1], "__")
		tmp2 := strings.Split(tmp[0], setting.FileRoot)
		filephyurl := strings.Join(tmp, "")
		if md5st, err = utils.HashFileMd5(filephyurl); err != nil {
			return err
		}
		_, atest := FetchAimiFile(map[string]interface{}{
			"hash_id": md5st,
		})
		if atest.Model.ID != 0 {
			continue
		}
		tag, _ := FetchTag(data.Tag{
			TagId: "5e50152d58adfe5f36e095f5",
		})
		aimifile := data.Aimifile{
			FileName:     tmp1[len(tmp1)-1],
			FileId:       salt,
			HashId:       md5st,
			RelativePath: strings.Join(tmp2, ""),
			Tags:         []*data.Tag{&tag},
		}
		var _ = db.Create(&aimifile).Error

		_ = os.Rename(filephyurl, tmp[0]+salt+"__"+tmp1[len(tmp1)-1])

	}

	return nil
}

func GenThumbAndImageFile(userpath, filetype string) error {
	if setting.FileRoot == userpath {
		return errors.New("User path is not right. Shall not be the same as root path.")
	}

	if re := strings.Split(userpath, setting.FileRoot); len(re) == 1 {
		return errors.New("User path is not right. Shall be under root path.")
	}

	PthSep := string(os.PathSeparator)
	xfiles, err := utils.GetAllFiles(userpath, filetype)
	if err != nil {
		fmt.Println(err)
		return err
	}

	_ = os.MkdirAll(setting.FileRoot+PthSep+"aimi_thumb"+PthSep, 0777)

	for _, file := range xfiles {
		tmp := strings.Split(file, "||")
		filephyurl := strings.Join(tmp, "")
		tmp1 := strings.Split(tmp[1], "__")
		fileId := tmp1[0]
		_, atest := FetchAimiFile(map[string]interface{}{
			"file_id": fileId,
		})
		width, height, err2 := utils.GenerateThumbnail(filephyurl, setting.FileRoot+PthSep+"aimi_thumb"+PthSep+tmp[1])
		if err2 != nil {
			return err2
		}
		db.Model(&atest).Update("imageinfo", strconv.Itoa(width)+","+strconv.Itoa(height)+"||")
	}
	return nil
}
