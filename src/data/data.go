package data

import (
	"github.com/jinzhu/gorm"
)

type (
	Base struct {
		ID int `json:"id"`
	}
	Auth struct {
		Base
		Aid    int    `json:"aid"`
		Uid    string `json:"uid"`
		Token  string `json:"token"`
		Logged int    `json:"logged"`
	}
	Aimifile struct {
		gorm.Model
		FileName     string `json:"fileName"`
		FileId       string `gorm:"primary_key" json:"fileId"`
		HashId       string `json:"hashId"`
		RelativePath string `json:"relativePath"`
		ImageInfo    string `json:"Imageinfo"`
		Tags         []*Tag `gorm:"many2many:aimifile_tags;"`
	}
	Tag struct {
		gorm.Model
		TagId     string      `gorm:"primary_key" json:"tagid"`
		TagLink   string      `json:"taglink"`
		TagName   string      `json:"tagname"`
		Aimifiles []*Aimifile `gorm:"many2many:aimifile_tags;"`
	}
	Relationship struct {
		Rid            int    `json:"rid"`
		TagTagId       string `json:"rsid"`
		AimifileFileId string `json:"fileId"`
		Heat           int    `json:"heat"`
	}
	User struct {
		UID       int    `json:"uid"`
		Userid    string `json:"userid"`
		Name      string `json:"name"`
		Password  string `json:"password"`
		Mail      string `json:"mail"`
		CreatedAt int    `json:"created"`
		LoggedAt  int    `json:"logged"`
	}
	Error struct {
		Code    string                 `json:"code"`             // 错误代码
		Message string                 `json:"message"`          // 错误信息
		Fields  map[string]interface{} `json:"fields,omitempty"` // 错误字段信息
	}
	Database struct {
		DB      interface{}
		Driver  string
		MaxOpen int
		MaxIdle int
		Name    string
		Source  string
	}
	Nekomusic struct {
		Lid      int    `json:"musicNo"`
		SongId   string `json:"songid"`
		SongName string `json:"songname"`
		AlbumId  string `json:"albumid"`
		Composer string `json:"composer"`
		Arranger string `json:"arranger"`
		Artist   string `json:"artist"`
		Lrc      string `json:"lrc"`
	}
	NekoAlbum struct {
		AID       int    `json:"aid"`
		AlbumId   string `json:"albumid"`
		AlbumName string `json:"albumname"`
		AlbumPic  string `json:"albumpic"`
	}
	NekofileBasic struct {
		FileNo             int    `gorm:"primary_key"`
		FileName           string `json:"fileName"`
		FileId             string `json:"fileId"`
		HashId             string `json:"hashId"`
		Created_Timestamp  int64  `json:"createdAt"`
		Modified_Timestamp int64  `json:"modifiedAt"`
		Relative_Path      string `json:"relativePath"`
	}
	Nekofile struct {
		NekofileBasic
		Src      string `json:"src"`
		Filetype string `json:"filetype"`
	}
	Pager struct {
		Pagenum  string `json:"pagenum"`
		Pagesize string `json:"pagesize"`
		Total    string `json:"total"`
	}
)

func (NekofileBasic) TableName() string {
	return "nekofile"
}
