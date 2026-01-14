package main

import (
	"gecaoji/service/myrpc"
	"log"

	"github.com/spf13/viper"
)

// initConfig 读取配置文件
func initConfig() {
	viper.SetConfigName("config")
	viper.AddConfigPath(".")
	err := viper.ReadInConfig()
	if err != nil {
		log.Fatal("init config fail", err)
		return
	}

}

func main() {
	initConfig()
	log.SetFlags(log.Llongfile | log.Ltime)
	// 初始化Mysq
	// databases.InitMysql()
	// 启动服务
	myrpc.StartServer()
}
