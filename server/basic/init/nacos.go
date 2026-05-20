package init

import (
	"fmt"
	"server/basic/config"
	"strings"

	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
	"github.com/spf13/viper"
)

func InitConfigClient() {
	viper.SetConfigFile("../config/dev.yaml")
	err := viper.ReadInConfig()
	if err != nil {
		panic("配置文件读取失败")
	}
	err = viper.Unmarshal(&config.NacosCfg)
	if err != nil {
		panic("配置文件解析失败")
	}
	fmt.Println("配置文件解析成功", config.NacosCfg)

	// Nacos服务器地址
	serverConfigs := []constant.ServerConfig{
		{
			IpAddr: config.NacosCfg.Nacos.IpAddr,
			Port:   uint64(config.NacosCfg.Nacos.Port),
		},
	}
	// 客户端配置
	clientConfig := constant.ClientConfig{
		NamespaceId:         config.NacosCfg.Nacos.NamespaceId, // 如果不需要命名空间，可以留空
		TimeoutMs:           5000,
		NotLoadCacheAtStart: true,
		LogDir:              "../tmp/nacos/log",
		CacheDir:            "../tmp/nacos/cache",
		LogLevel:            "debug",
	}

	// 创建配置客户端
	configClient, err := clients.CreateConfigClient(map[string]interface{}{
		"serverConfigs": serverConfigs,
		"clientConfig":  clientConfig,
	})
	if err != nil {
		panic("创建配置客户端失败")
	}

	//从Nacos配置中心获取配置项
	configData, err := configClient.GetConfig(vo.ConfigParam{
		DataId: config.NacosCfg.Nacos.DataId,
		Group:  config.NacosCfg.Nacos.Group,
	})
	if err != nil {
		panic("配置项获取失败")
	}

	viper.Reset()
	viper.SetConfigType("yaml")
	err = viper.ReadConfig(strings.NewReader(configData))
	if err != nil {
		panic("配置中心配置读取失败")
	}
	err = viper.Unmarshal(&config.Config)
	if err != nil {
		panic("配置中心配置解析失败")
	}
	fmt.Println("配置中心配置解析成功", config.Config)

}
