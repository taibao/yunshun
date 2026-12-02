// Package config 负责加载应用配置。
//
// 优先级：环境变量 > configs/config.yaml > 内置默认值。
// 本地开发时会在当前目录及上级目录查找 .env 并加载，便于复用根目录 .env。
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

// Config 是应用的全部配置。
type Config struct {
	App      AppConfig
	DB       DBConfig
	Redis    RedisConfig
	JWT      JWTConfig
	MinIO    MinIOConfig
	AI       AIConfig
	SMS      SMSConfig
	CORS     CORSConfig
	Log      LogConfig
	Security SecurityConfig
}

// SecurityConfig 是应用层数据加密配置（如 AI API Key）。
type SecurityConfig struct {
	EncryptionKey string `mapstructure:"encryption_key"`
}

type AppConfig struct {
	Name string `mapstructure:"name"`
	Env  string `mapstructure:"env"` // dev / test / prod
	Port int    `mapstructure:"port"`
}

type DBConfig struct {
	Host           string `mapstructure:"host"`
	Port           int    `mapstructure:"port"`
	User           string `mapstructure:"user"`
	Password       string `mapstructure:"password"`
	Name           string `mapstructure:"name"`
	Charset        string `mapstructure:"charset"`
	MaxOpen        int    `mapstructure:"max_open"`
	MaxIdle        int    `mapstructure:"max_idle"`
	MaxLifeMinutes int    `mapstructure:"max_life_minutes"`
}

type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
}

type JWTConfig struct {
	Issuer         string `mapstructure:"issuer"`
	AccessSecret   string `mapstructure:"access_secret"`
	RefreshSecret  string `mapstructure:"refresh_secret"`
	AccessTTLHours int    `mapstructure:"access_ttl_hours"`
	RefreshTTLDays int    `mapstructure:"refresh_ttl_days"`
}

type MinIOConfig struct {
	Endpoint  string `mapstructure:"endpoint"`
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
	Bucket    string `mapstructure:"bucket"`
	UseSSL    bool   `mapstructure:"use_ssl"`
	PublicURL string `mapstructure:"public_url"` // 浏览器可访问的基址；为空时按 endpoint 拼
}

type AIConfig struct {
	Provider       string `mapstructure:"provider"`
	BaseURL        string `mapstructure:"base_url"`
	APIKey         string `mapstructure:"api_key"`
	Model          string `mapstructure:"model"`
	TimeoutSeconds int    `mapstructure:"timeout_seconds"`
}

type SMSConfig struct {
	Provider        string `mapstructure:"provider"` // mock / aliyun
	AccessKeyID     string `mapstructure:"access_key_id"`
	AccessKeySecret string `mapstructure:"access_key_secret"`
	SignName        string `mapstructure:"sign_name"`
	TemplateCode    string `mapstructure:"template_code"`
}

type CORSConfig struct {
	AllowOrigins string `mapstructure:"allow_origins"` // 逗号分隔
}

// Origins 把逗号分隔配置拆为切片。
func (c CORSConfig) Origins() []string {
	parts := strings.Split(c.AllowOrigins, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

type LogConfig struct {
	Level string `mapstructure:"level"`
	File  string `mapstructure:"file"` // 为空时只输出到 stdout
}

// DBDSN 生成 GORM / migrate 可用的 MySQL DSN。
func (c DBConfig) DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Asia%%2FShanghai&multiStatements=true",
		c.User, c.Password, c.Host, c.Port, c.Name, c.Charset,
	)
}

// RedisAddr 返回 host:port。
func (c RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// IsProd 判断是否生产环境。
func (c Config) IsProd() bool {
	return strings.EqualFold(c.App.Env, "prod") || strings.EqualFold(c.App.Env, "production")
}

// Load 加载配置。
func Load() (*Config, error) {
	loadDotEnv()

	v := viper.New()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.SetTypeByDefaultValue(true)
	v.SetConfigFile(findConfigFile())
	v.SetConfigType("yaml")

	setDefaults(v)
	bindEnv(v)

	if path := findConfigFile(); path != "" {
		if err := v.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("read config file %s: %w", path, err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) validate() error {
	if c.JWT.AccessSecret == "" || c.JWT.RefreshSecret == "" {
		return fmt.Errorf("jwt.access_secret / jwt.refresh_secret 不能为空")
	}
	if c.JWT.AccessSecret == c.JWT.RefreshSecret {
		return fmt.Errorf("jwt.access_secret 与 jwt.refresh_secret 不能相同")
	}
	if c.DB.Name == "" || c.DB.User == "" {
		return fmt.Errorf("db.name / db.user 不能为空")
	}
	if c.App.Port <= 0 || c.App.Port > 65535 {
		return fmt.Errorf("app.port 非法: %d", c.App.Port)
	}
	if c.Log.Level != "" {
		switch strings.ToLower(c.Log.Level) {
		case "debug", "info", "warn", "error":
		default:
			return fmt.Errorf("log.level 非法: %s", c.Log.Level)
		}
	}
	return nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("app.name", "yunshu")
	v.SetDefault("app.env", "dev")
	v.SetDefault("app.port", 8080)

	v.SetDefault("db.host", "127.0.0.1")
	v.SetDefault("db.port", 3307)
	v.SetDefault("db.user", "yunshu")
	v.SetDefault("db.password", "YunShu@2024")
	v.SetDefault("db.name", "yunshu")
	v.SetDefault("db.charset", "utf8mb4")
	v.SetDefault("db.max_open", 50)
	v.SetDefault("db.max_idle", 10)
	v.SetDefault("db.max_life_minutes", 60)

	v.SetDefault("redis.host", "127.0.0.1")
	v.SetDefault("redis.port", 6380)
	v.SetDefault("redis.password", "")
	v.SetDefault("redis.db", 0)

	v.SetDefault("jwt.issuer", "yunshu")
	v.SetDefault("jwt.access_secret", "dev-access-secret-change-me")
	v.SetDefault("jwt.refresh_secret", "dev-refresh-secret-change-me")
	v.SetDefault("jwt.access_ttl_hours", 2)
	v.SetDefault("jwt.refresh_ttl_days", 7)

	v.SetDefault("minio.endpoint", "127.0.0.1:9000")
	v.SetDefault("minio.access_key", "")
	v.SetDefault("minio.secret_key", "")
	v.SetDefault("minio.bucket", "yunshu")
	v.SetDefault("minio.use_ssl", false)
	v.SetDefault("minio.public_url", "")

	v.SetDefault("ai.provider", "deepseek")
	v.SetDefault("ai.base_url", "https://api.deepseek.com")
	v.SetDefault("ai.api_key", "")
	v.SetDefault("ai.model", "deepseek-chat")
	v.SetDefault("ai.timeout_seconds", 60)

	v.SetDefault("sms.provider", "mock")
	v.SetDefault("sms.access_key_id", "")
	v.SetDefault("sms.access_key_secret", "")
	v.SetDefault("sms.sign_name", "")
	v.SetDefault("sms.template_code", "")

	v.SetDefault("cors.allow_origins", "http://localhost:5173,http://localhost:5174")
	v.SetDefault("log.level", "info")
	v.SetDefault("log.file", "")

	v.SetDefault("security.encryption_key", "dev-encryption-key-change-me")
}

// bindEnv 显式绑定环境变量，兼容 docker-compose 的 MYSQL_* / REDIS_* / MINIO_* 变量。
func bindEnv(v *viper.Viper) {
	_ = v.BindEnv("app.name", "APP_NAME")
	_ = v.BindEnv("app.env", "APP_ENV")
	_ = v.BindEnv("app.port", "APP_PORT", "PORT")

	_ = v.BindEnv("db.host", "DB_HOST")
	_ = v.BindEnv("db.port", "DB_PORT", "MYSQL_PORT")
	_ = v.BindEnv("db.user", "DB_USER", "MYSQL_USER")
	_ = v.BindEnv("db.password", "DB_PASSWORD", "MYSQL_PASSWORD")
	_ = v.BindEnv("db.name", "DB_NAME", "MYSQL_DATABASE")
	_ = v.BindEnv("db.max_open", "DB_MAX_OPEN")
	_ = v.BindEnv("db.max_idle", "DB_MAX_IDLE")

	_ = v.BindEnv("redis.host", "REDIS_HOST")
	_ = v.BindEnv("redis.port", "REDIS_PORT")
	_ = v.BindEnv("redis.password", "REDIS_PASSWORD")
	_ = v.BindEnv("redis.db", "REDIS_DB")

	_ = v.BindEnv("jwt.issuer", "JWT_ISSUER")
	_ = v.BindEnv("jwt.access_secret", "JWT_ACCESS_SECRET")
	_ = v.BindEnv("jwt.refresh_secret", "JWT_REFRESH_SECRET")
	_ = v.BindEnv("jwt.access_ttl_hours", "JWT_ACCESS_TTL_HOURS")
	_ = v.BindEnv("jwt.refresh_ttl_days", "JWT_REFRESH_TTL_DAYS")

	_ = v.BindEnv("minio.endpoint", "MINIO_ENDPOINT")
	_ = v.BindEnv("minio.access_key", "MINIO_ACCESS_KEY", "MINIO_ROOT_USER")
	_ = v.BindEnv("minio.secret_key", "MINIO_SECRET_KEY", "MINIO_ROOT_PASSWORD")
	_ = v.BindEnv("minio.bucket", "MINIO_BUCKET")
	_ = v.BindEnv("minio.use_ssl", "MINIO_USE_SSL")
	_ = v.BindEnv("minio.public_url", "MINIO_PUBLIC_URL")

	_ = v.BindEnv("ai.provider", "AI_PROVIDER")
	_ = v.BindEnv("ai.base_url", "AI_BASE_URL")
	_ = v.BindEnv("ai.api_key", "AI_API_KEY")
	_ = v.BindEnv("ai.model", "AI_MODEL")
	_ = v.BindEnv("ai.timeout_seconds", "AI_TIMEOUT_SECONDS")

	_ = v.BindEnv("sms.provider", "SMS_PROVIDER")
	_ = v.BindEnv("sms.access_key_id", "ALIYUN_ACCESS_KEY_ID")
	_ = v.BindEnv("sms.access_key_secret", "ALIYUN_ACCESS_KEY_SECRET")
	_ = v.BindEnv("sms.sign_name", "ALIYUN_SMS_SIGN_NAME")
	_ = v.BindEnv("sms.template_code", "ALIYUN_SMS_TEMPLATE_CODE")

	_ = v.BindEnv("cors.allow_origins", "CORS_ALLOW_ORIGINS")
	_ = v.BindEnv("log.level", "LOG_LEVEL")
	_ = v.BindEnv("log.file", "LOG_FILE")

	_ = v.BindEnv("security.encryption_key", "SECURITY_ENCRYPTION_KEY")
}

// loadDotEnv 依次尝试当前目录与上级目录的 .env；不存在时静默跳过。
func loadDotEnv() {
	for _, p := range []string{".env", "../.env", "../../.env"} {
		if _, err := os.Stat(p); err == nil {
			_ = godotenv.Load(p)
			return
		}
	}
}

func findConfigFile() string {
	for _, p := range []string{"configs/config.yaml", "../configs/config.yaml", "../../configs/config.yaml"} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// GetBoolEnv 是给其他包用的小工具，避免重复 strconv 导入。
func GetBoolEnv(key string, fallback bool) bool {
	if raw := os.Getenv(key); raw != "" {
		if b, err := strconv.ParseBool(raw); err == nil {
			return b
		}
	}
	return fallback
}

// Timeout 把秒数配置转为 time.Duration。
func (c AIConfig) Timeout() time.Duration {
	if c.TimeoutSeconds <= 0 {
		return 60 * time.Second
	}
	return time.Duration(c.TimeoutSeconds) * time.Second
}
