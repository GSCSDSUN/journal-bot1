package dao

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() (err error) {
	db, err := gorm.Open(postgres.New(postgres.Config{
		//DSN: "host=192.168.124.3 port=5432 user=postgres dbname=nel_auth password=qazqaz123477 sslmode=disable TimeZone=Asia/Shanghai",
		DSN:                  "host=192.168.1.108 port=5432 user=postgres dbname=journal password=qazqaz123477 sslmode=disable TimeZone=Asia/Shanghai",
		PreferSimpleProtocol: true, // disables implicit prepared statement usage. By default pgx automatically uses the extended protocol
	}), &gorm.Config{})

	if err != nil {
		return err
	}
	db.Logger.LogMode(logger.Info)
	db.Debug()

	DB = db
	SetDefault(db)
	return
}
