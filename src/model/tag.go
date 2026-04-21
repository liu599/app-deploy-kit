package model

import (
	"github.com/liu599/FileServer/src/data"
	"github.com/liu599/FileServer/src/utils"
)

func FetchTagList() ([]data.Tag, error) {
	var tags []data.Tag
	err := db.Find(&tags)
	return tags, err.Error
}

func FetchTag(minquery data.Tag) (data.Tag, error) {
	var tags data.Tag
	err := db.Where(&minquery).Find(&tags)
	return tags, err.Error
}

func FetchTagMap(minquery data.Tag) (data.Tag, error) {
	var tag data.Tag
	err := db.FirstOrCreate(&tag, &minquery)
	return tag, err.Error
}

func CreateTag(minquery data.Tag) error {
	err := db.Create(&minquery)
	return err.Error
}

func DeleteTag(minquery data.Tag) error {
	tag, err := FetchTag(minquery)
	if err != nil {
		return err
	}
	utils.SafeDelete(db, tag)
	return nil
}

func UpdateTag(minquery data.Tag) error {
	db.Model(&minquery).Updates(minquery)
	return nil
}
