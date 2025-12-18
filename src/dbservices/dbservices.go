package dbservices

import (
	"fmt"
	"database/sql"
	"besbmailserver/types"
	"besbmailserver/log"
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
	log.Logmessage(fmt.Sprintf("SQL: Getjobs() indul."), 3)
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
			log.Logmessage(fmt.Sprintf("Scan hiba a Getjobs() függvényben: %v", err), 1)
			continue
		}
		jobs = append(jobs, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	log.Logmessage(fmt.Sprintf("OK: Getjobs(): %d rekord.", len(jobs)), 3)
	return jobs, nil
}