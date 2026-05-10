package database

import (
	"fmt"
	"time"

	"github.com/rs/zerolog/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitPostgreDB(cfg DBConfig) *gorm.DB {
	// dsn := "postgres://postgres:password@localhost:5432/genedu"
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Ho_Chi_Minh",
		cfg.GetDBHost(),
		cfg.GetDBUser(),
		cfg.GetDBPass(),
		cfg.GetDBName(),
		cfg.GetDBPort(),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		SkipDefaultTransaction: true, // tăng performance
		PrepareStmt:            true, // cache statement
	})

	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect PostgreSQL")
	}

	// lấy underlying sql.DB để config pool
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect PostgreSQL")
	}

	// cấu hình connection pool
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)
	fmt.Println("✅ Connected to PostgreSQL successfully")

	return db
}
