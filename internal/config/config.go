package config

import (
	"fmt"
	"os"

	"github.com/ghodss/yaml"
)

type config struct {
	TgBotToken     string       `json:"tg_bot_token" yaml:"tg_bot_token"`
	Api            string       `json:"api" yaml:"api"`
	AdminHost      string       `json:"admin_host" yaml:"admin_host"`
	PaymentAddress string       `json:"payment_address" yaml:"payment_address"`
	TgService      string       `json:"tg_service" yaml:"tg_service"`
	TZ             string       `json:"tz" yaml:"tz"`
	MySQLConfig    *MySQLConfig `json:"mysql" yaml:"mysql"`
	RedisConfig    *RedisConfig `json:"redis" yaml:"redis"`
}

// MySQLConfig MySQL数据库配置
type MySQLConfig struct {
	Host     string `json:"host" yaml:"host"`
	Config   string `json:"config" yaml:"config"`
	Username string `json:"username" yaml:"username"`
	Password string `json:"password" yaml:"password"`
	Port     string `json:"port" yaml:"port"`
	DB       string `json:"db" yaml:"db"`
	Debug    bool   `json:"debug" yaml:"debug"`
}

// RedisConfig redis配置
type RedisConfig struct {
	Host     string `json:"host" yaml:"host"`
	Password string `json:"password" yaml:"password"`
	Port     int    `json:"port" yaml:"port"`
	DB       int    `json:"db" yaml:"db"`
}

var Config = new(config)

// Init 初始化
func Init(file string) error {
	yamlData, err := os.ReadFile(file)
	if err != nil {
		fmt.Println(err)
		return err
	}
	if err := yaml.Unmarshal(yamlData, Config); err != nil {
		return err
	}
	return nil
}
