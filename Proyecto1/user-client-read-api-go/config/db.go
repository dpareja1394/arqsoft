package config

import (
	"gorm.io/gorm/schema"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	dsn := "host=localhost user=vbcinemauser password=c1n3m4! dbname=vbcinemadb port=5432 sslmode=disable TimeZone=America/Bogota"
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
	})
	if err != nil {
		log.Fatal("Error al conectar a la base de datos:", err)
	}

	DB = database
}
