package config

type Mysql struct {
	User     string
	Password string
	Host     string
	Port     int
	Database string
}
type Redis struct {
	Addr     string
	Password string
	Database int
}
type Es struct {
	Host string
}
type HYSmsSend struct {
	Account  string
	Password string
}
type AddConfig struct {
	Mysql     Mysql
	Redis     Redis
	Es        Es
	HYSmsSend HYSmsSend
}

type Nacos struct {
	IpAddr      string
	Port        int
	NamespaceId string
	DataId      string
	Group       string
}
type NacosConfig struct {
	Nacos Nacos
}
