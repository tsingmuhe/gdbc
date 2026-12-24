package gdbc

import "database/sql"

func scanRow(row *sql.Row, dest any) error {
	row.Scan()

}
