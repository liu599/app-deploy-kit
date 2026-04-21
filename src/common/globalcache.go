package common

import (
	"fmt"
	"time"
)

type GlobalCache struct {
	Expire int
	Data   interface{}
}

const GLOBAL_CACHE_DEFAULT_EXPIRE = 600

var AppGlobalCache = map[string]GlobalCache{}

// 获取缓存
// GetGlobalCache

func GetGlobalCache(key string) (interface{}, error) {
	data, exists := AppGlobalCache[key]
	if !exists {
		return nil, fmt.Errorf("全局缓存不存在")
	}
	if int64(data.Expire) < time.Now().Unix() {
		return nil, fmt.Errorf("缓存资源已过期")
	}
	return nil, nil // FIXME
}

func SetGlobalCache(key string, data interface{}, expire int) {
	if expire < -1 {
		delete(AppGlobalCache, key)
		return
	} else if expire != -1 {
		expire = int(time.Now().Unix()) + expire
	}
	AppGlobalCache[key] = GlobalCache{
		Expire: expire,
		Data:   data,
	}
}
