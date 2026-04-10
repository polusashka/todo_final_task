package db

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var db *sql.DB

const schema = `CREATE TABLE scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
    title VARCHAR,
    comment TEXT,
    repeat VARCHAR
);`

func Init(dbFile string) error {

	dir := filepath.Dir(dbFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	_, err := os.Stat(dbFile)
	install := os.IsNotExist(err)

	if install {
		file, err := os.Create(dbFile)
		if err != nil {
			return err
		}
		file.Close()
	}

	db, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}

	if install {
		_, err = db.Exec(schema)
		if err != nil {
			db.Close()
			return err
		}
	}

	return nil
}
