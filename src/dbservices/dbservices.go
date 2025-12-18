package dbservices

import (
	"fmt"
	"database/sql"
	"besbmailserver/types"
	_ "github.com/go-sql-driver/mysql"
)

var (
	mysqlDSN string
	conn *sql.DB
	err error
)

func Init(dsn string) error {
	mysqlDSN = dsn
	conn, err = sql.Open("mysql", mysqlDSN)
	if err != nil {
		return err
	} 
	return nil
}

func GetJobs() ([]types.Posta, error) {
	if conn == nil {
		return nil, sql.ErrConnDone
	}

	rows, err := conn.Query(`
		SELECT id, filename, cimek, statusz, probak
		FROM posta
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []types.Posta
	for rows.Next() {
		var p types.Posta
		if err := rows.Scan(&p.ID, &p.Filename, &p.Cimek, &p.Statusz, &p.Probak); err != nil {
			fmt.Println("Scan hiba:", err)
			continue
		}
		jobs = append(jobs, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return jobs, nil
}