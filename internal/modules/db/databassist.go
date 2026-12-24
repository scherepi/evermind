package db
// a databassist is a module component that manages a database connection.
// this could be a connection to an external 
import (
	"database/sql"
	
	"https://github.com/mattn/go-sqlite3"
)

type Databassist interface {
	Start() bool
	Status() bool
	Connect() bool // establish the database connection
	Stop() bool // stop the databassist as a whole
}
