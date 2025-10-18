package db

import (
	"ecommerce/config"
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func getConnectionString(cnf *config.DBConfig) string {
	connString := fmt.Sprintf(
		"user=%s password=%s dbname=%s host=%s port=%d",
		cnf.User,
		cnf.Password,
		cnf.Name,
		cnf.Host,
		cnf.Port,
	)
	if !cnf.EnableSSLMode {
		connString += " sslmode=disable"
	}
	return connString
}

func NewConnection(cnf *config.DBConfig) (*sqlx.DB, error) {
	dbSource := getConnectionString(cnf)
	dbCon, err := sqlx.Connect("postgres", dbSource)

	if err != nil {
		fmt.Println(err) // Consider logging in production
		return nil, err
	}
	return dbCon, nil
}
