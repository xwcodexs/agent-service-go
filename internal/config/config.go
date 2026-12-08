package config

import (
	"errors"
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	ServerPort  int
	DatabaseDSN string
	// 第 10 章新增：数据库驱动名（sqlite 或 mysql），不填默认 sqlite。
	DatabaseDriver string
	// 第 10 章新增：MySQL 的 DSN，只有 driver: mysql 时才用。
	MySQLDSN       string
	// 第 10 章新增：Redis 地址（如 127.0.0.1:6379），空着表示不用缓存。
	RedisAddr string
}

func Load(path string) (*Config, error) {
	viper.SetConfigFile(path)
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("database.driver", "sqlite")
	if err := viper.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) && !os.IsNotExist(err) {
			return nil, err
		}
	}
	return &Config{
		ServerPort:       viper.GetInt("server.port"),
		DatabaseDSN:      viper.GetString("database.dsn"),
		DatabaseDriver:   viper.GetString("database.driver"),
		MySQLDSN:       viper.GetString("database.mysql_dsn"),
		RedisAddr:        viper.GetString("redis.addr"),
	}, nil
}
