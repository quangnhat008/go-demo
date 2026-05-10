package internal

import (
	"log"
	"time"

	"github.com/spf13/viper"
)

// Config chứa toàn bộ thông số của ứng dụng
type Config struct {
	Port              string        `mapstructure:"PORT"`
	LogFilename       string        `mapstructure:"LOG_FILENAME"`
	LogMaxSize        int           `mapstructure:"LOG_MAX_SIZE"`
	ServerReadTimeout time.Duration `mapstructure:"SERVER_READ_TIMEOUT"`
	WriteTimeout      time.Duration `mapstructure:"SERVER_WRITE_TIMEOUT"`
	DBUser            string        `mapstructure:"DB_USER"`
	DBPass            string        `mapstructure:"DB_PASS"`
	DBHost            string        `mapstructure:"DB_HOST"`
	DBPort            string        `mapstructure:"DB_PORT"`
	DBName            string        `mapstructure:"DB_NAME"`
	PRIVATE_KEY       string        `mapstructure:"PRIVATE_KEY"`
	PUBLIC_KEY        string        `mapstructure:"PUBLIC_KEY"`
}

// Thực thi interface DBConfig
func (c Config) GetDBUser() string     { return c.DBUser }
func (c Config) GetDBPass() string     { return c.DBPass }
func (c Config) GetDBHost() string     { return c.DBHost }
func (c Config) GetDBPort() string     { return c.DBPort }
func (c Config) GetDBName() string     { return c.DBName }
func (c Config) GetPrivateKey() string { return c.PRIVATE_KEY }
func (c Config) GetPublicKey() string  { return c.PUBLIC_KEY }

var Env Config

// LoadConfig sẽ đọc file .env và nạp vào biến Env
func LoadConfig() {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv() // Cho phép ghi đè bằng biến môi trường hệ thống

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("⚠️ Không tìm thấy file .env, dùng mặc định: %v", err)
	}

	// Đổ dữ liệu từ viper vào struct Env
	if err := viper.Unmarshal(&Env); err != nil {
		log.Fatalf("❌ Không thể nạp cấu hình: %v", err)
	}
}
