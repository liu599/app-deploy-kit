package model

import (
	"github.com/liu599/FileServer/src/data"
	"github.com/liu599/FileServer/src/utils"
)

func FetchTagList() ([]data.Tag, error) {
	var tags []data.Tag
	err := db.Find(&tags).Error
	return tags, err
}

func FetchTag(minquery data.Tag) (data.Tag, error) {
	var tags data.Tag
	err := db.Where(&minquery).Find(&tags).Error
	return tags, err
}

func FetchTagMap(minquery data.Tag) (data.Tag, error) {
	var tag data.Tag
	err := db.Where(&minquery).FirstOrCreate(&tag).Error
	return tag, err
}

func CreateTag(minquery data.Tag) error {
	return db.Create(&minquery).Error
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
	return db.Model(&minquery).Updates(minquery).Error
}
