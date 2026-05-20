package model

import (
	"server/basic/config"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username string `gorm:"type:varchar(30);comment:用户名" json:"username"`
	Password string `gorm:"type:varchar(32);comment:密码" json:"password"`
}

func (u *User) GetUserInfoByUsername(username string) error {
	return config.DB.Where("username = ?", username).Find(&u).Error

}

func (u *User) Register() error {
	return config.DB.Create(&u).Error
}

type ElderService struct {
	gorm.Model
	ServiceName       string  `gorm:"type:varchar(30);comment:服务名称" json:"service_name"`
	ServicePrice      float64 `gorm:"type:decimal(8,2);comment:服务价格" json:"service_price"`
	ServiceCategoryId int     `gorm:"type:int;comment:服务分类" json:"service_category_id"`
}
type ServiceCategory struct {
	gorm.Model
	CategoryName string `gorm:"type:varchar(30);comment:分类名称" json:"category_name"`
}
type ServiceStock struct {
	gorm.Model
	ElderServiceId int `gorm:"type:int;comment:服务id" json:"elder_service_id"`
	Stock          int `gorm:"type:int;comment:剩余库存" json:"stock"`
}
type Order struct {
	gorm.Model
	OrderNo      string  `gorm:"type:varchar(32);comment:订单号" json:"order_no"`
	ServicePrice float64 `gorm:"type:decimal(8,1);comment:订单总价" json:"service_price"`
	Address      string  `gorm:"type:varchar(30);comment:地址" json:"address"`
	Data         string  `gorm:"type:varchar(30);comment:预约日期" json:"data"`
	Status       int     `gorm:"type:int;comment:订单状态 0-待支付，1-已支付，2-消费中，3-已结束，4-已取消" json:"status"`
}
type OrderItem struct {
	gorm.Model
	OrderId        int     `gorm:"type:int;comment:订单id" json:"order_id"`
	ElderServiceId int     `gorm:"type:int;comment:服务id" json:"elder_service_id"`
	Price          float64 `gorm:"type:decimal(8,2);comment:金额小计" json:"price"`
	Count          int     `gorm:"type:int;comment:购买数量" json:"count"`
}
type Payment struct {
	gorm.Model
	OrderId int    `gorm:"type:int;comment:订单id" json:"order_id"`
	Kind    string `gorm:"type:enum('微信','支付宝');comment:支付方式" json:"kind"`
	Status  int    `gorm:"type:int;comment:支付状态 0-待支付，1-支付中，2-支付成功，3-支付失败，4-已取消" json:"status"`
}
