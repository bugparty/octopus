package migrate

import (
	"path/filepath"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestFixStatsHourlyCompositePKSQLite_RecoversPartialMigrationWithoutOutputTime(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "migrate-004-partial.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	if err := db.Exec(`
		CREATE TABLE stats_hourlies_old (
			date TEXT NOT NULL,
			hour INTEGER NOT NULL,
			input_token INTEGER,
			output_token INTEGER,
			input_cost REAL,
			output_cost REAL,
			wait_time INTEGER,
			request_success INTEGER,
			request_failed INTEGER,
			PRIMARY KEY (hour)
		)
	`).Error; err != nil {
		t.Fatalf("create old table: %v", err)
	}
	if err := db.Exec(`
		INSERT INTO stats_hourlies_old (
			date, hour, input_token, output_token, input_cost, output_cost,
			wait_time, request_success, request_failed
		) VALUES ('20260428', 8, 10, 20, 0.1, 0.2, 300, 4, 1)
	`).Error; err != nil {
		t.Fatalf("insert old row: %v", err)
	}

	// Simulate a previous failed run: the new table was created, but migration
	// failed before stats_hourlies_old could be copied and dropped.
	if err := db.Exec(`
		CREATE TABLE stats_hourlies (
			date TEXT NOT NULL,
			hour INTEGER NOT NULL,
			input_token INTEGER,
			output_token INTEGER,
			input_cost REAL,
			output_cost REAL,
			wait_time INTEGER,
			output_time INTEGER,
			request_success INTEGER,
			request_failed INTEGER,
			PRIMARY KEY (date, hour)
		)
	`).Error; err != nil {
		t.Fatalf("create incomplete new table: %v", err)
	}

	if err := fixStatsHourlyCompositePKSQLite(db); err != nil {
		t.Fatalf("fixStatsHourlyCompositePKSQLite() error = %v", err)
	}

	if db.Migrator().HasTable("stats_hourlies_old") {
		t.Fatal("stats_hourlies_old should be dropped after recovery")
	}

	var got struct {
		Date           string
		Hour           int
		InputToken     int64
		OutputToken    int64
		OutputTime     int64
		RequestSuccess int64
		RequestFailed  int64
	}
	if err := db.Raw(`
		SELECT date, hour, input_token, output_token, output_time, request_success, request_failed
		FROM stats_hourlies
		WHERE date = '20260428' AND hour = 8
	`).Scan(&got).Error; err != nil {
		t.Fatalf("query migrated row: %v", err)
	}

	if got.InputToken != 10 || got.OutputToken != 20 || got.OutputTime != 0 ||
		got.RequestSuccess != 4 || got.RequestFailed != 1 {
		t.Fatalf("migrated row mismatch: %+v", got)
	}
}
