package pgdb

import (
	"context"
	"errors"
	"os"
	"testing"
)

func TestOpenRequiresURL(t *testing.T) {
	if _, err := Open(context.Background(), "", 0); !errors.Is(err, ErrNoDatabase) {
		t.Fatal(err)
	}
}

func TestMigrateTwice(t *testing.T) {
	url := os.Getenv("PS5_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("PS5_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := Open(ctx, url, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	ddl := `CREATE TABLE IF NOT EXISTS ps5_pgdb_probe (id int PRIMARY KEY)`
	for i := 0; i < 2; i++ {
		if err := Migrate(ctx, pool, ddl); err != nil {
			t.Fatal(err)
		}
	}
	pool.Exec(ctx, `DROP TABLE ps5_pgdb_probe`)
}
