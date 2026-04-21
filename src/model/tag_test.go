package model

import (
	"testing"

	"github.com/liu599/FileServer/src/data"
	"github.com/liu599/FileServer/src/utils"
	"github.com/stretchr/testify/assert"
)

func TestDeleteTag(t *testing.T) {
	requireLegacyMySQLTests(t)
	tag := data.Tag{
		TagId:   "test_id",
		TagLink: "test_link",
		TagName: "TAG",
	}
	// FIXME: After testing once, the tag is soft_deleted, which makes CreateTag error
	assert.Equal(t, nil, CreateTag(tag))
	assert.Equal(t, false, utils.SafeDelete(db, tag))

	found, err := FetchTag(tag)
	assert.Equal(t, nil, err)
	assert.Equal(t, true, utils.SafeDelete(db, found))
}
