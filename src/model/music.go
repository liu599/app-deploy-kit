package model

import (
	"github.com/liu599/FileServer/src/data"
)

func FetchMusicList() ([]data.Nekomusic, error) {
	var music []data.Nekomusic
	err := db.Find(&music)
	return music, err.Error
}

func FetchMusic(query data.Nekomusic) (data.Nekomusic, error) {
	var music data.Nekomusic
	err := db.Where(&query).Find(&music)
	return music, err.Error
}

func CreateMusicItem(file data.Nekomusic) error {
	if !db.NewRecord(file) {
		return nil
	}
	return db.Create(&file).Error
}
