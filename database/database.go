// Package database membuka koneksi ke MySQL/MariaDB.
package database

import (
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/base64"
	"fmt"
	"net"
	"time"

	"github.com/go-sql-driver/mysql"

	"katering/config"
)

func Connect(c config.Config) (*sql.DB, error) {
	cfg := mysql.NewConfig()
	cfg.User = c.DBUser
	cfg.Passwd = c.DBPass
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(c.DBHost, c.DBPort)
	cfg.DBName = c.DBName
	cfg.ParseTime = true // DATETIME -> time.Time (UTC)
	cfg.Loc = time.UTC
	cfg.Params = map[string]string{"charset": "utf8mb4", "sql_mode": "'STRICT_ALL_TABLES,NO_ENGINE_SUBSTITUTION'"}
	// Aiven MySQL requires TLS. DB_TLS_CA_B64 is the base64-encoded Aiven CA PEM.
	if c.DBTLSCAB64 != "" {
		caPEM, err := base64.StdEncoding.DecodeString(c.DBTLSCAB64)
		if err != nil {
			return nil, fmt.Errorf("DB_TLS_CA_B64 bukan base64 yang valid: %w", err)
		}
		roots := x509.NewCertPool()
		if !roots.AppendCertsFromPEM(caPEM) {
			return nil, fmt.Errorf("DB_TLS_CA_B64 tidak berisi sertifikat CA PEM yang valid")
		}
		if err := mysql.RegisterTLSConfig("aiven", &tls.Config{
			RootCAs: roots, ServerName: c.DBHost, MinVersion: tls.VersionTLS12,
		}); err != nil {
			return nil, fmt.Errorf("gagal mendaftarkan konfigurasi TLS Aiven: %w", err)
		}
		cfg.TLSConfig = "aiven"
	}
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(20)
	db.SetConnMaxLifetime(5 * time.Minute)
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}
