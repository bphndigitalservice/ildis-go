package tests

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
)

type LegacyMySQL struct {
	Host     string
	Port     int
	Username string
	Password string
}

type LegacyUser struct {
	ID       int
	Username string
	Email    string
}

var (
	legacyMySQLOnce sync.Once
	legacyMySQL     LegacyMySQL
	legacyMySQLErr  error
	legacyMySQLCmd  *exec.Cmd
	legacyMySQLDir  string
)

func StartLegacyMySQL(t testing.TB) LegacyMySQL {
	t.Helper()
	legacyMySQLOnce.Do(startLegacyMySQL)
	if legacyMySQLErr != nil {
		t.Skipf("MySQL truly cannot be started: %v", legacyMySQLErr)
	}
	return legacyMySQL
}

func StopLegacyMySQL() {
	if legacyMySQLCmd != nil && legacyMySQLCmd.Process != nil {
		_ = legacyMySQLCmd.Process.Kill()
		_, _ = legacyMySQLCmd.Process.Wait()
	}
	if legacyMySQLDir != "" {
		_ = os.RemoveAll(legacyMySQLDir)
	}
}

func startLegacyMySQL() {
	dir, err := os.MkdirTemp("", "ildis-setup-mysql-*")
	if err != nil {
		legacyMySQLErr = err
		return
	}
	legacyMySQLDir = dir

	install := exec.Command("mariadb-install-db", "--datadir="+dir, "--auth-root-authentication-method=normal")
	if out, err := install.CombinedOutput(); err != nil {
		legacyMySQLErr = fmt.Errorf("mariadb-install-db: %w (%s)", err, strings.TrimSpace(string(out)))
		return
	}

	port, err := freeTCPPort()
	if err != nil {
		legacyMySQLErr = err
		return
	}

	socket := filepath.Join(dir, "mysql.sock")
	cmd := exec.Command("mysqld",
		"--datadir="+dir,
		fmt.Sprintf("--port=%d", port),
		"--bind-address=127.0.0.1",
		"--socket="+socket,
		"--pid-file="+filepath.Join(dir, "mysqld.pid"),
		"--innodb-buffer-pool-size=64M",
	)
	logFile, err := os.Create(filepath.Join(dir, "mysqld.log"))
	if err != nil {
		legacyMySQLErr = err
		return
	}
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := cmd.Start(); err != nil {
		legacyMySQLErr = fmt.Errorf("start mysqld: %w", err)
		return
	}
	legacyMySQLCmd = cmd

	adminDSN := fmt.Sprintf("root@unix(%s)/", socket)
	deadline := time.Now().Add(15 * time.Second)
	var db *sql.DB
	for time.Now().Before(deadline) {
		db, err = sql.Open("mysql", adminDSN)
		if err == nil {
			err = db.Ping()
		}
		if err == nil {
			break
		}
		if db != nil {
			_ = db.Close()
			db = nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	if err != nil {
		legacyMySQLErr = fmt.Errorf("ping disposable mysqld: %w", err)
		return
	}
	defer db.Close()

	for _, stmt := range []string{
		`CREATE USER IF NOT EXISTS 'ildis'@'127.0.0.1' IDENTIFIED BY 'ildis'`,
		`CREATE USER IF NOT EXISTS 'ildis'@'localhost' IDENTIFIED BY 'ildis'`,
		`GRANT ALL PRIVILEGES ON *.* TO 'ildis'@'127.0.0.1' WITH GRANT OPTION`,
		`GRANT ALL PRIVILEGES ON *.* TO 'ildis'@'localhost' WITH GRANT OPTION`,
		`FLUSH PRIVILEGES`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			legacyMySQLErr = fmt.Errorf("grant disposable mysql user: %w", err)
			return
		}
	}

	legacyMySQL = LegacyMySQL{
		Host:     "127.0.0.1",
		Port:     port,
		Username: "ildis",
		Password: "ildis",
	}
}

func freeTCPPort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}

func (m LegacyMySQL) CreateFixture(t testing.TB, users []LegacyUser) string {
	t.Helper()
	dbName := fmt.Sprintf("ildis_legacy_%d", time.Now().UnixNano())
	admin, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%d)/", m.Username, m.Password, m.Host, m.Port))
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()

	if _, err := admin.Exec("CREATE DATABASE `" + dbName + "`"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		drop, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%d)/", m.Username, m.Password, m.Host, m.Port))
		if err != nil {
			return
		}
		defer drop.Close()
		_, _ = drop.Exec("DROP DATABASE IF EXISTS `" + dbName + "`")
	})

	legacy, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true", m.Username, m.Password, m.Host, m.Port, dbName))
	if err != nil {
		t.Fatal(err)
	}
	defer legacy.Close()

	for _, stmt := range []string{
		`CREATE TABLE ` + "`user`" + ` (
			id INT PRIMARY KEY,
			username VARCHAR(255) NOT NULL,
			email VARCHAR(255) NULL,
			password_hash VARCHAR(255) NULL,
			status INT NOT NULL DEFAULT 10,
			picture VARCHAR(255) NULL,
			suspended_until DATETIME NULL,
			created_at DATETIME NULL,
			updated_at DATETIME NULL
		)`,
		`CREATE TABLE document (
			id INT PRIMARY KEY,
			tipe_dokumen INT NOT NULL DEFAULT 1
		)`,
		`CREATE TABLE frontend_config (
			id INT PRIMARY KEY,
			nama_konfig VARCHAR(255) NOT NULL,
			isi_konfig TEXT NULL
		)`,
		`INSERT INTO frontend_config (id, nama_konfig, isi_konfig) VALUES (1, 'instansi', 'Kabupaten Bogor')`,
	} {
		if _, err := legacy.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}

	for _, user := range users {
		if _, err := legacy.Exec(
			"INSERT INTO `user` (id, username, email, password_hash, status, created_at, updated_at) VALUES (?, ?, ?, ?, 10, NOW(), NOW())",
			user.ID, user.Username, user.Email, "$2y$10$abcdefghijklmnopqrstuuabcdefghijklmnopqrstuuabcdefghijklmn",
		); err != nil {
			t.Fatal(err)
		}
	}

	return dbName
}

func NewMigrationClient(t *testing.T, opts ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	var databaseURL string
	t.Cleanup(func() {
		if databaseURL == "" {
			return
		}
		truncateCommittedTestWrites(t, databaseURL)
	})

	client := New(t, opts...)
	databaseURL = config.From(client.Context()).Database.URL
	if !strings.Contains(databaseURL, "_test_") {
		t.Fatalf("refusing to run migration writes against non-test database %q", databaseURL)
	}
	return client
}

func truncateCommittedTestWrites(t *testing.T, databaseURL string) {
	t.Helper()
	if !strings.Contains(databaseURL, "_test_") {
		t.Errorf("refusing to truncate non-test database %q", databaseURL)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Errorf("open test database for cleanup: %v", err)
		return
	}
	defer pool.Close()

	rows, err := pool.Query(ctx, `SELECT tablename FROM pg_tables WHERE schemaname = 'public' AND tablename <> 'migrations'`)
	if err != nil {
		t.Errorf("list test tables: %v", err)
		return
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Errorf("scan test table: %v", err)
			return
		}
		tables = append(tables, `"`+strings.ReplaceAll(name, `"`, `""`)+`"`)
	}
	if err := rows.Err(); err != nil {
		t.Errorf("iterate test tables: %v", err)
		return
	}
	if len(tables) == 0 {
		return
	}
	if _, err := pool.Exec(ctx, "TRUNCATE "+strings.Join(tables, ", ")+" RESTART IDENTITY CASCADE"); err != nil {
		t.Errorf("truncate committed test writes: %v", err)
	}
}
