package util_test

import (
	"testing"

	"github.com/shopware/shopware-operator/internal/util"
	"github.com/stretchr/testify/assert"
)

func TestDatabaseConnectionStringTest(t *testing.T) {
	dbSpec := &util.DatabaseSpec{
		Host:     "host",
		Port:     1234,
		Version:  "v2",
		User:     "user",
		Name:     "testName",
		Options:  "tls-version=TLSv1.3&auth-method=AUTO",
		Password: []byte("password"),
	}

	b := util.GenerateDatabaseURLForShopware(dbSpec)
	assert.Equal(t, "mysql://user:password@host:1234/testName?serverVersion=v2&tls-version=TLSv1.3&auth-method=AUTO", string(b))
}

func TestIsMariaDBVersion(t *testing.T) {
	tests := map[string]bool{
		"10.11.6-MariaDB-1:10.11.6+maria~ubu2204-log": true,
		"11.4.2-MariaDB":            true,
		"5.5.5-10.6.16-MariaDB-log": true,
		"10.6.14-MariaDB-cll-lve":   true,
		"8.0.36":                    false,
		"8.4.0-commercial":          false,
		"5.7.44-log":                false,
		"8.0.35-27 Percona Server (GPL), Release 27": false,
		"": false,
	}
	for version, want := range tests {
		assert.Equal(t, want, util.IsMariaDBVersion(version), version)
	}
}
