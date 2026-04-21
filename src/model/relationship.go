package model

import (
	"github.com/liu599/FileServer/src/data"
	"github.com/liu599/FileServer/src/utils"
)

func FetchRelationships() ([]data.Relationship, error) {
	var relationships []data.Relationship
	err := db.Find(&relationships)
	return relationships, err.Error
}

func CreateRelationship(relationship data.Relationship) error {
	err := db.Create(&relationship)
	return err.Error
}

func FetchRelationship(relationship data.Relationship) (data.Relationship, error) {
	var relationships data.Relationship
	err := db.Where(&relationship).Find(&relationships)
	return relationships, err.Error
}

func DeleteRelationship(relationship data.Relationship) error {
	r, err := FetchRelationship(relationship)
	if err != nil {
		return err
	}
	utils.SafeDelete(db, r)
	return nil
}
