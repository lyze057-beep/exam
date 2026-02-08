package bootstrap

import (
	"6/work/exam/internal/framwork/db"
	"6/work/exam/internal/framwork/nacos"
	"6/work/exam/internal/framwork/redis"
)

func Init() error {
	// 1. 初始化nacos（从Nacos获取完整配置）
	nacos.InitNacos()

	// 2. 获取从Nacos获取的配置
	appConfig := nacos.GetAppConfig()

	// 3. 初始化数据库（使用从Nacos获取的配置）
	db.InitMysql(&appConfig.Mysql)

	// 4. 初始化Redis（使用从Nacos获取的配置）
	redis.InitRedis(&appConfig.Redis)

	// 5. 初始化ES
	db.InitEs()

	return nil
}
