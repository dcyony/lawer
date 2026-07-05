package database

import (
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"law-project/backend/migrations"

	"gorm.io/gorm"
)

func RunMigrations(db *gorm.DB) error {
	if err := db.Exec(`
		create table if not exists schema_migrations (
			version varchar(255) primary key,
			applied_at timestamptz not null default now()
		)
	`).Error; err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	entries, err := fs.ReadDir(migrations.UpFS, ".")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}

	var files []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasSuffix(name, ".up.sql") {
			files = append(files, name)
		}
	}
	sort.Strings(files)

	for _, file := range files {
		version := strings.TrimSuffix(file, ".up.sql")
		var count int64
		if err := db.Raw("select count(1) from schema_migrations where version = ?", version).Scan(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}

		content, err := migrations.UpFS.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", file, err)
		}
		if err := db.Exec(string(content)).Error; err != nil {
			return fmt.Errorf("apply migration %s: %w", file, err)
		}
		if err := db.Exec("insert into schema_migrations(version) values (?)", version).Error; err != nil {
			return fmt.Errorf("record migration %s: %w", file, err)
		}
	}

	return nil
}
