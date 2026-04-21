package common

import (
	"github.com/liu599/FileServer/src/setting"
	"gopkg.in/olivere/elastic.v5"
	"log"
)

var Client *elastic.Client

func AssignEs() {
	var err error
	Client, err = elastic.NewClient(
		elastic.SetURL(setting.EsApi),
		elastic.SetSniff(false),
	)
	if err != nil {
		log.Fatal("Cannot create Es Client:", err)
	}
}