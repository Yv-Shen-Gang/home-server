package config

import (
	"context"

	"github.com/go-redis/redis/v8"
	"github.com/olivere/elastic/v7"
	"gorm.io/gorm"
)

var DB *gorm.DB
var Rdb *redis.Client
var Ctx = context.Background()
var Config AddConfig
var NacosCfg NacosConfig
var Esc *elastic.Client
