package database

import (
	"fmt"

	"github.com/rs/zerolog/log"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Interface này định nghĩa những gì Database cần
type DBConfig interface {
	GetDBUser() string
	GetDBPass() string
	GetDBHost() string
	GetDBPort() string
	GetDBName() string
}

func InitDB(cfg DBConfig) *gorm.DB {
	// dsn := `user:pass@tcp(127.0.0.1:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local`
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.GetDBUser(),
		cfg.GetDBPass(),
		cfg.GetDBHost(),
		cfg.GetDBPort(),
		cfg.GetDBName(),
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal().Err(err).Msg("Kết nối DB thất bại")
	}
	return db
}
