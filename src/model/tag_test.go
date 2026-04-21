package model

import (
	"fmt"
	"testing"
	"time"

	"github.com/liu599/FileServer/src/data"
	"github.com/stretchr/testify/assert"
)

func TestDeleteTag(t *testing.T) {
	requireLegacyMySQLTests(t)
	uniq := fmt.Sprintf("%d", time.Now().UnixNano())
	tag := data.Tag{
		TagId:   "test_id_" + uniq,
		TagLink: "test_link_" + uniq,
		TagName: "TAG_" + uniq,
	}

	assert.Equal(t, nil, CreateTag(tag))

	found, err := FetchTag(tag)
	assert.Equal(t, nil, err)
	assert.Equal(t, tag.TagId, found.TagId)

	assert.Equal(t, nil, DeleteTag(tag))

	_, err = FetchTag(tag)
	assert.NotNil(t, err)
}
