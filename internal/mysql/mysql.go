package mysql

import (
	"fmt"
	"log"
	"tg-bot/internal/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// DB 定义gorm初始变量
var DB *gorm.DB

// InitMysql 初始化mysql连接
func InitMysql(cfg *config.MySQLConfig) (err error) {
	// 连接MySQL驱动
	dsn := fmt.Sprintf(
		"%s:%s@(%s:%s)/%s?%s",
		cfg.Username,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DB,
		cfg.Config,
	)
	DB, err = gorm.Open(
		mysql.New(mysql.Config{
			// data source name.
			DSN: dsn,
			// default size for string fields.
			DefaultStringSize: 256,
			// disable datetime precision, which not supported before MySQL 5.6.
			DisableDatetimePrecision: true,
			// drop & create when rename index, rename index not supported before MySQL 5.7, MariaDB.
			DontSupportRenameIndex: true,
			// `change` when rename column, rename column not supported before MySQL 8, MariaDB.
			DontSupportRenameColumn: true,
			// auto configure based on currently MySQL version.
			SkipInitializeWithVersion: false,
		}),
		&gorm.Config{
			PrepareStmt: true,
		},
	)
	if err != nil {
		log.Println(err)
		return
	}
	// Debug模式下输出sql信息
	if cfg.Debug {
		DB = DB.Debug()
	}
	return
}
