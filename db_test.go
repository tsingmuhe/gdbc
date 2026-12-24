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

	type User struct {
		Id       int64   `db:"id"`
		Username string  `db:"username"`
		Password *string `db:"password"`
	}

	password, err := db.QueryRow[**User](context.Background(), "select id,username,password from im.users where id = $1", 1)
	if err != nil {
		if err == sql.ErrNoRows {
			return
		}
		fmt.Println(err)
	} else {
		fmt.Println(password)
	}
}
