package init

import (
	"fmt"
	"server/basic/config"
	"server/model"
	"sync"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func MysqlInit() {
	once := sync.Once{}
	once.Do(Mysql)
}
func Mysql() {
	var err error
	data := config.Config.Mysql
	dsn := fmt.Sprintf("%v:%v@tcp(%v:%v)/%v?charset=utf8mb4&parseTime=True&loc=Local",
		data.User,
		data.Password,
		data.Host,
		data.Port,
		data.Database,
	)
	config.DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("数据库连接失败")
	}
	fmt.Println("数据库连接成功")
	err = config.DB.AutoMigrate(
		&model.User{},
		&model.Order{},
		&model.ElderService{},
		&model.ServiceCategory{},
		&model.ServiceStock{},
		&model.OrderItem{},
		&model.Payment{},
	)
	if err != nil {
		panic("数据表迁移失败")
	}
	fmt.Println("数据表迁移成功")
	sqlDB, err := config.DB.DB()
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)
}
