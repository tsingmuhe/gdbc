package gdbc

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/tsingmuhe/gdbc/postgres"
)

func TestRow_Scan(t *testing.T) {
	pool, _ := postgres.Open("postgresql://postgres:admin@localhost:5432/appdb", 0, 0, 0)

	db := New(pool)
	password, err := db.QueryRow[sql.NullString](context.Background(), "select password from im.users where id = $1", 2)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(password)
	}
}
