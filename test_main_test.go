package main

import (
	"b_habit_api/db"
	"b_habit_api/internal/config"
	"fmt"
	"os"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var testDB *gorm.DB
var adminDB *gorm.DB
var testDBName string

func TestMain(m *testing.M) {
	cfg := config.Load()
	adminDSN := cfg.DB.DSN()

	var err error
	adminDB, err = gorm.Open(postgres.Open(adminDSN), &gorm.Config{})
	if err != nil {
		panic(fmt.Sprintf("failed to connect admin db: %v", err))
	}

	testDBName = prefixedTestDBName(cfg.DB.Name)
	exists, err := databaseExists(adminDB, testDBName)
	if err != nil {
		panic(fmt.Sprintf("failed to check existing test db %s: %v", testDBName, err))
	}
	if exists {
		dropTestDB()
	}

	if err := adminDB.Exec(fmt.Sprintf("CREATE DATABASE %s", quoteIdent(testDBName))).Error; err != nil {
		panic(fmt.Sprintf("failed to create test db %s: %v", testDBName, err))
	}

	testCfg := cfg.DB
	testCfg.Name = testDBName
	testDSN := testCfg.DSN()
	testDB, err = gorm.Open(postgres.Open(testDSN), &gorm.Config{})
	if err != nil {
		dropTestDB()
		panic(fmt.Sprintf("failed to connect test db: %v", err))
	}

	db.MigrateDB(testDB)

	exitCode := m.Run()
	closeTestDBConn()
	dropTestDB()
	os.Exit(exitCode)
}

func prefixedTestDBName(baseName string) string {
	name := "test_" + baseName
	if len(name) > 63 {
		return name[:63]
	}
	return name
}

func databaseExists(conn *gorm.DB, name string) (bool, error) {
	var exists bool
	err := conn.Raw("SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = ?)", name).Scan(&exists).Error
	return exists, err
}

func quoteIdent(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}

func closeTestDBConn() {
	if testDB == nil {
		return
	}
	sqlDB, err := testDB.DB()
	if err != nil {
		return
	}
	_ = sqlDB.Close()
}

func dropTestDB() {
	if adminDB == nil || testDBName == "" {
		return
	}

	_ = adminDB.Exec(
		"SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = ?",
		testDBName,
	).Error
	_ = adminDB.Exec(fmt.Sprintf("DROP DATABASE IF EXISTS %s", quoteIdent(testDBName))).Error
}
