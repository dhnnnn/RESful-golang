package config

import (
	"database/sql"
	"fmt"
	"resfull-api/helper"
	_ "github.com/lib/pq"
	"github.com/rs/zerolog/log"
)

const (
	host     = "localhost"
	port     = 5432
	user     = "postgres"
	password = "postgres"
	dbname   = "resfull_api"
)

func DatabaseConnection() *sql.DB {
	sqlindfo := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable", host, port, user, password, dbname)
	
	db, err := sql.Open("postgres", sqlindfo)
	helper.PanicIfErr(err)

	err = db.Ping()
	helper.PanicIfErr(err)

	log.Info().Msg("Database connection established successfully")

	return db
}