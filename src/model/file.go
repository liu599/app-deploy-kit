package model

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/liu599/FileServer/src/data"
	"github.com/liu599/FileServer/src/utils"
	"gopkg.in/mgo.v2/bson"
)

func FetchFileList() ([]data.Nekofile, error) {
	var files []data.Nekofile
	err := db.Find(&files)
	return files, err.Error
}

func FetchFile(query data.Nekofile) (data.Nekofile, error) {
	var file data.Nekofile
	err := db.Where(&query).Find(&file)
	if err.Error != nil {
		return file, err.Error
	}
	file.Src = utils.GenSource(file.Relative_Path, file.FileId, "__", file.FileName)
	return file, nil
}

func CreateFile(file data.NekofileBasic) error {
	if !db.NewRecord(file) {
		return nil
	}
	return db.Create(&file).Error
}

func FixPath(userpath string, filetype string) error {
	var mdst string
	var err2 error
	timestamp := time.Now().Unix()
	xfiles, err := utils.GetAllFiles(userpath, filetype)
	if err != nil {
		return err
	}
	for _, file := range xfiles {
		salt := bson.NewObjectId().Hex()
		tmp := strings.Split(file, "||")
		tmp2 := strings.Split(tmp[0], userpath)
		tmp3 := strings.Split(userpath, "/")
		filephyurl := strings.Join(tmp, "")
		if mdst, err = utils.HashFileMd5(filephyurl); err != nil {
			return err
		}
		fmt.Printf("获取的文件为[%s]， salt[%s], md5[%s], url[%v]\n", tmp3[len(tmp3)-1], salt, mdst, url.PathEscape(filepath.FromSlash(strings.Join(tmp2, ""))))

		if err2 = CreateFile(data.NekofileBasic{
			FileId:             salt,
			HashId:             mdst,
			FileName:           tmp[1],
			Created_Timestamp:  timestamp,
			Modified_Timestamp: timestamp,
			Relative_Path:      url.PathEscape(filepath.FromSlash(strings.Join(tmp2, ""))),
		}); err2 != nil {
			fmt.Println("create File Error")
			// TODO: List failure files
			continue
		}

		realName := strings.Split(tmp[1], "__")

		err = os.Rename(filephyurl, tmp[0]+salt+"__"+realName[len(realName)-1])

		if err != nil {
			return err
		}
	}
	return err2
}
