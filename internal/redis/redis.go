package redis

import (
	"fmt"
	"tg-bot/internal/config"

	"github.com/redis/go-redis/v9"
)

//var pool *redis.Pool
//var redisLock *redsync.Redsync

var Redis *redis.Client

// InitRedis 初始化redis
func InitRedis(cfg *config.RedisConfig) error {
	//pool = &redis.Pool{
	//	MaxIdle:     20,
	//	IdleTimeout: 240 * time.Second,
	//	MaxActive:   50,
	//	Dial: func() (redis.Conn, error) {
	//		c, err := redis.Dial(
	//			"tcp",
	//			fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
	//		)
	//		if err != nil {
	//			return nil, err
	//		}
	//		if cfg.Password != "" {
	//			if _, err := c.Do("AUTH", cfg.Password); err != nil {
	//				c.Close()
	//				return nil, err
	//			}
	//		}
	//		return c, err
	//	},
	//	TestOnBorrow: func(c redis.Conn, t time.Time) error {
	//		_, err := c.Do("PING")
	//		return err
	//	},
	//}
	//redisLock = redsync.New([]redsync.Pool{pool})
	Redis = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})
	return nil
}

// GetRedisConn 获取redis连接
//func GetRedisConn() (redis.Conn, error) {
//	conn := pool.Get()
//	return conn, conn.Err()
//}
