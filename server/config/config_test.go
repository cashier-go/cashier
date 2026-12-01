package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var parsedConfig = &Config{
	Server: &Server{
		UseTLS:          true,
		TLSKey:          "server.key",
		TLSCert:         "server.crt",
		Addr:            "127.0.0.1",
		Port:            443,
		User:            "nobody",
		CookieSecret:    "supersecret",
		CSRFSecret:      "supersecret",
		HTTPLogFile:     "cashierd.log",
		ShutdownTimeout: "30s",
		DrainDelay:      "15s",
		Database: Database{
			Type:     "mysql",
			Username: "user",
			Password: "passwd",
			Address:  "localhost:3306",
		},
	},
	Auth: &Auth{
		OauthClientID:     "client_id",
		OauthClientSecret: "secret",
		OauthCallbackURL:  "https://sshca.example.com/auth/callback",
		Provider:          "google",
		ProviderOpts:      map[string]string{"domain": "example.com"},
		UsersWhitelist:    []string{"a_user"},
	},
	SSH: &SSH{
		SigningKey:           "signing_key",
		AdditionalPrincipals: []string{"ec2-user", "ubuntu"},
		MaxAge:               "720h",
		Permissions:          []string{"permit-pty", "permit-X11-forwarding", "permit-port-forwarding", "permit-user-rc"},
	},
	AWS: &AWS{
		Region:    "us-east-1",
		AccessKey: "abcdef",
		SecretKey: "omg123",
	},
	Vault: &Vault{
		Address: "https://vault:8200",
		Token:   "abc-def-456-789",
	},
}

func TestConfigParser(t *testing.T) {
	c, err := ReadConfig("testdata/test.config")
	if err != nil {
		t.Error(err)
	}
	assert.Equal(t, parsedConfig, c)
}

func TestConfigVerify(t *testing.T) {
	_, err := ReadConfig("testdata/empty.config")
	assert.Contains(t, err.Error(), "missing ssh config section", "missing server config section", "missing auth config section")
}

func TestShutdownDurations(t *testing.T) {
	s := &Server{ShutdownTimeout: "1m"}
	shutdownTimeout := s.ShutdownTimeoutDuration()
	assert.Equal(t, time.Minute, shutdownTimeout)
	drainDelay := s.DrainDelayDuration()
	assert.Zero(t, drainDelay)
}

func TestInvalidShutdownDurations(t *testing.T) {
	err := verifyConfig(&Config{
		Auth:   &Auth{},
		SSH:    &SSH{},
		Server: &Server{ShutdownTimeout: "soon", DrainDelay: "7"},
	})
	assert.ErrorContains(t, err, "invalid shutdown_timeout")
	assert.ErrorContains(t, err, "invalid drain_delay")
}

func TestAdditionalPrincipalsEmptyString(t *testing.T) {
	err := verifyConfig(&Config{
		Auth:   &Auth{},
		SSH:    &SSH{AdditionalPrincipals: []string{"", "ubuntu"}},
		Server: &Server{},
	})
	assert.ErrorContains(t, err, "additional_principals cannot contain empty strings")
}
