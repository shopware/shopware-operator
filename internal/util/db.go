package util

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"os/exec"
	"strings"

	"github.com/go-sql-driver/mysql"
	v1 "github.com/shopware/shopware-operator/api/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func GenerateDatabaseURLForShopware(spec *DatabaseSpec) []byte {
	urlP := url.QueryEscape(string(spec.Password))

	var options string
	if spec.Options != "" {
		options = "&" + spec.Options
	}

	plain := fmt.Sprintf(
		"mysql://%s:%s@%s:%d/%s?serverVersion=%s%s",
		spec.User,
		urlP,
		spec.Host,
		spec.Port,
		spec.Name,
		spec.Version,
		options,
	)
	return []byte(plain)
}

func GenerateDatabaseURLForGo(spec *DatabaseSpec) []byte {
	plain := fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s",
		spec.User,
		spec.Password,
		spec.Host,
		spec.Port,
		spec.Name,
	)

	return []byte(plain)
}

func GetDBSpec(ctx context.Context, store v1.Store, r client.Client) (*DatabaseSpec, error) {
	var dbHost string
	if store.Spec.Database.HostRef.Name != "" {
		hostSecret := new(corev1.Secret)
		if err := r.Get(ctx, types.NamespacedName{
			Namespace: store.Namespace,
			Name:      store.Spec.Database.HostRef.Name,
		}, hostSecret); err != nil {
			return nil, err
		}
		dbHost = string(hostSecret.Data[store.Spec.Database.HostRef.Key])
	} else {
		dbHost = store.Spec.Database.Host
	}

	dbSecret := new(corev1.Secret)
	if err := r.Get(ctx, types.NamespacedName{
		Namespace: store.Namespace,
		Name:      store.Spec.Database.PasswordSecretRef.Name,
	}, dbSecret); err != nil {
		return nil, err
	}

	var password []byte
	var ok bool
	if password, ok = dbSecret.Data[store.Spec.Database.PasswordSecretRef.Key]; !ok {
		return nil, fmt.Errorf("password key %s not found in secret %s", store.Spec.Database.PasswordSecretRef.Key, store.Spec.Database.PasswordSecretRef.Name)
	}

	spec := &DatabaseSpec{
		Host:                           dbHost,
		Password:                       password,
		User:                           store.Spec.Database.User,
		Port:                           store.Spec.Database.Port,
		Name:                           store.Spec.Database.Name,
		Version:                        store.Spec.Database.Version,
		Options:                        store.Spec.Database.Options,
		TLSClientCertificate:           store.Spec.Database.TLS.ClientCertificate,
		TLSDontVerifyServerCertificate: store.Spec.Database.TLS.DontVerifyServerCertificate,
	}

	tlsRequired := store.Spec.Database.TLS.SecretName != "" || store.Spec.Database.RequiresTLSSecret()
	if !tlsRequired {
		return spec, nil
	}
	if store.Spec.Database.TLS.SecretName == "" {
		return nil, fmt.Errorf("database tls secretName is required when sslMode is REQUIRED")
	}

	tlsSecret := new(corev1.Secret)
	if err := r.Get(ctx, types.NamespacedName{
		Namespace: store.Namespace,
		Name:      store.Spec.Database.TLS.SecretName,
	}, tlsSecret); err != nil {
		return nil, fmt.Errorf("get database tls secret: %w", err)
	}
	if spec.TLSCA, ok = tlsSecret.Data["ca.crt"]; !ok || len(spec.TLSCA) == 0 {
		return nil, fmt.Errorf("ca.crt key not found in database tls secret %s", store.Spec.Database.TLS.SecretName)
	}
	if spec.TLSClientCertificate {
		if spec.TLSCert, ok = tlsSecret.Data["tls.crt"]; !ok || len(spec.TLSCert) == 0 {
			return nil, fmt.Errorf("tls.crt key not found in database tls secret %s", store.Spec.Database.TLS.SecretName)
		}
		if spec.TLSKey, ok = tlsSecret.Data["tls.key"]; !ok || len(spec.TLSKey) == 0 {
			return nil, fmt.Errorf("tls.key key not found in database tls secret %s", store.Spec.Database.TLS.SecretName)
		}
	}

	return spec, nil
}

func GetMysqlShell(ctx context.Context, spec DatabaseSpec) *exec.Cmd {
	return exec.CommandContext(ctx,
		"mysqlsh",
		"--mysql",
		"--schema", "shopware",
		"-h"+spec.Host,
		"-u"+spec.User,
		"-p"+string(spec.Password),
		"--js",
	)
}

// OpenSQLDB opens a connection pool to the database of spec, using TLS when
// a CA is set. The caller closes it.
func OpenSQLDB(spec *DatabaseSpec) (*sql.DB, error) {
	port := spec.Port
	if port == 0 {
		port = 3306
	}
	config := mysql.NewConfig()
	config.User = spec.User
	config.Passwd = string(spec.Password)
	config.Net = "tcp"
	config.Addr = net.JoinHostPort(spec.Host, fmt.Sprintf("%d", port))
	config.DBName = spec.Name

	if len(spec.TLSCA) > 0 {
		tlsConfig, err := databaseTLSConfig(spec)
		if err != nil {
			return nil, err
		}
		config.TLS = tlsConfig
	}

	connector, err := mysql.NewConnector(config)
	if err != nil {
		return nil, err
	}
	return sql.OpenDB(connector), nil
}

func TestSQLConnection(ctx context.Context, spec *DatabaseSpec) error {
	db, err := OpenSQLDB(spec)
	if err != nil {
		return err
	}
	//nolint:errcheck
	defer db.Close()
	err = db.PingContext(ctx)
	if err != nil {
		// Error 1049 (42000): Unknown database
		if mysqlErr, ok := err.(*mysql.MySQLError); ok && mysqlErr.Number == 1049 {
			return nil
		}
		return err
	}

	return nil
}

// SchemaSize is the measured data size of a schema and the server it came from.
type SchemaSize struct {
	// DataBytes is the summed DATA_LENGTH of the schema's tables: the rows
	// without indexes, which is what a logical dump writes.
	DataBytes int64
	// ServerVersion is the VERSION() string of the server.
	ServerVersion string
	// MariaDB is true when the server is MariaDB. MariaDB reads table
	// statistics from InnoDB, which recalculates them after about 10% of a
	// table's rows changed, so there is no cache to refresh.
	MariaDB bool
	// StatsRefreshed is true when MySQL's information_schema statistics cache
	// was bypassed for this query (MySQL 8). False on MySQL 5.7, which has no
	// such setting, and always false on MariaDB.
	StatsRefreshed bool
}

// IsMariaDBVersion reports whether a VERSION() string is from MariaDB, for
// example "10.11.6-MariaDB-1:10.11.6+maria~ubu2204-log".
func IsMariaDBVersion(version string) bool {
	return strings.Contains(strings.ToLower(version), "mariadb")
}

// schemaDataBytesQuery sums the table data of a schema. MariaDB reports
// system-versioned tables (with row history) as 'SYSTEM VERSIONED' instead of
// 'BASE TABLE'; MySQL never uses that value, so one query fits both.
const schemaDataBytesQuery = "SELECT COALESCE(SUM(DATA_LENGTH), 0) FROM information_schema.TABLES " +
	"WHERE TABLE_SCHEMA = ? AND TABLE_TYPE IN ('BASE TABLE', 'SYSTEM VERSIONED')"

// SchemaDataBytes measures the table data size of schema on MySQL or MariaDB.
func SchemaDataBytes(ctx context.Context, db *sql.DB, schema string) (SchemaSize, error) {
	var size SchemaSize

	// The session variable only applies to one connection, so pin one.
	conn, err := db.Conn(ctx)
	if err != nil {
		return size, fmt.Errorf("get database connection: %w", err)
	}
	//nolint:errcheck
	defer conn.Close()

	if err := conn.QueryRowContext(ctx, "SELECT VERSION()").Scan(&size.ServerVersion); err != nil {
		return size, fmt.Errorf("query server version: %w", err)
	}
	size.MariaDB = IsMariaDBVersion(size.ServerVersion)

	if !size.MariaDB {
		// MySQL 8 caches table statistics for 24h by default; read them fresh.
		// MySQL 5.7 does not know the variable and keeps its cached values.
		_, setErr := conn.ExecContext(ctx, "SET SESSION information_schema_stats_expiry = 0")
		size.StatsRefreshed = setErr == nil
	}

	if err := conn.QueryRowContext(ctx, schemaDataBytesQuery, schema).Scan(&size.DataBytes); err != nil {
		return size, fmt.Errorf("query schema data size: %w", err)
	}
	return size, nil
}

func databaseTLSConfig(spec *DatabaseSpec) (*tls.Config, error) {
	roots := x509.NewCertPool()
	if ok := roots.AppendCertsFromPEM(spec.TLSCA); !ok {
		return nil, fmt.Errorf("parse database TLS CA certificate")
	}

	config := &tls.Config{
		RootCAs:            roots,
		InsecureSkipVerify: spec.TLSDontVerifyServerCertificate, //nolint:gosec // explicitly configured by the Store
	}
	if !spec.TLSClientCertificate {
		return config, nil
	}

	certificate, err := tls.X509KeyPair(spec.TLSCert, spec.TLSKey)
	if err != nil {
		return nil, fmt.Errorf("parse database TLS client certificate: %w", err)
	}
	config.Certificates = []tls.Certificate{certificate}
	return config, nil
}
