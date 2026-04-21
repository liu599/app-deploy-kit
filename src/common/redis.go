package common

import "github.com/garyburd/redigo/redis"

var AppRedisClient map[string]*redis.Pool
//var REDIS_KEY string = "AIMI_LOVE_UPLOAD"
//var REDIS_TAG_EDIT_UPLOAD_WAIT_KEY string = "tag_edit_upload_wait" // 管理员用户提交的等待执行队列

func AssignRedisItem(name string) {
	AppRedisClient = map[string]*redis.Pool{}
	AppRedisClient[name] = &redis.Pool{
		Dial:   func() (redis.Conn, error) {
			c, err := redis.DialURL("https://xxxx")
			if err != nil {
				return nil, err
			}
			return c, nil
		},
		TestOnBorrow: nil,
		MaxIdle:      4,
		MaxActive:    2,
		IdleTimeout:  600,
		Wait:         false,
	}
}
