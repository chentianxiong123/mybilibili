// Package config 提供统一配置读取，基于 viper。
//
// 设计目标：
//   - 环境变量为唯一权威来源（与既有 os.Getenv 语义完全一致：空值回退默认值）；
//   - 未来可平滑接入配置文件（设置 CONFIG_FILE 指向 yaml/json/toml 即可），
//     无需改动任何调用点；
//   - 类型化 getter 统一转换逻辑，避免各服务重复写 if v == "" { v = default }。
//
// 用法：
//
//	dsn := config.String("PG_DSN", "postgres://localhost/mydb")
//	port := config.Int("SMTP_PORT", 25)
//	secure := config.Bool("COOKIE_SECURE", false)
package config

import (
	"strconv"
	"strings"
	"sync"

	"github.com/spf13/viper"
)

var (
	once sync.Once
	v    *viper.Viper
)

// instance 返回全局 viper 实例（懒加载，线程安全）。
func instance() *viper.Viper {
	once.Do(func() {
		v = viper.New()
		v.AutomaticEnv()
		// 允许用点号分层的 key 映射到下划线环境变量（预留给配置文件）。
		v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

		// 可选配置文件：未设置时纯 env，不影响现有部署。
		if path := v.GetString("CONFIG_FILE"); path != "" {
			v.SetConfigFile(path)
			// 配置缺失/格式错误不阻断启动，仍走 env + 默认值。
			_ = v.ReadInConfig()
		}
	})
	return v
}

// String 读取字符串配置。空值回退 def，与 os.Getenv 判空语义一致。
func String(key, def string) string {
	if s := instance().GetString(key); s != "" {
		return s
	}
	return def
}

// Int 读取整数配置。解析失败或空值回退 def。
func Int(key string, def int) int {
	s := instance().GetString(key)
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

// Bool 读取布尔配置。解析失败或空值回退 def。
func Bool(key string, def bool) bool {
	s := instance().GetString(key)
	if s == "" {
		return def
	}
	b, err := strconv.ParseBool(s)
	if err != nil {
		return def
	}
	return b
}

// AllKeys 返回当前已知的配置键（env + 已加载配置文件），供诊断接口使用。
func AllKeys() []string { return instance().AllKeys() }
