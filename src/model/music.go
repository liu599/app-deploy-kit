package model

import (
	"github.com/liu599/FileServer/src/data"
)

func FetchMusicList() ([]data.Nekomusic, error) {
	var music []data.Nekomusic
	err := db.Find(&music).Error
	return music, err
}

func FetchMusic(query data.Nekomusic) (data.Nekomusic, error) {
	var music data.Nekomusic
	err := db.Where(&query).Find(&music).Error
	return music, err
}

func CreateMusicItem(file data.Nekomusic) error {
	return db.Create(&file).Error
}
