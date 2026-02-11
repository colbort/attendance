package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"tg-bot/internal"
	"tg-bot/internal/config"
	"tg-bot/internal/mysql"
	"tg-bot/internal/redis"
)

func main() {
	flag.Parse()
	var configFile *string = nil
	if os.Getenv("DEBUG") != "" {
		configFile = flag.String("f", "config/config_dev.yaml", "set config file which will loading.")
	} else {
		configFile = flag.String("f", "config/config.yaml", "set config file which will loading.")
	}
	err := config.Init(*configFile)
	if err != nil {
		panic(fmt.Sprintf("配置文件初始化失败 %v", err))
	}
	err = mysql.InitMysql(config.Config.MySQLConfig)
	if err != nil {
		panic(fmt.Sprintf("数据库初始化失败 %v", err))
	}
	err = redis.InitRedis(config.Config.RedisConfig)
	if err != nil {
		panic(fmt.Sprintf("Redis初始化失败 %v", err))
	}
	bot := internal.NewTgBot()
	bot.Run()
	q := make(chan os.Signal, 1)
	signal.Notify(q, syscall.SIGHUP, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM)
	for {
		switch s := <-q; s {
		case syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGINT:
			log.Fatalf("got signal %s; stop server", s)
		case syscall.SIGHUP:
			log.Fatalf("got signal %s; go to deamon", s)
		}
	}
}
