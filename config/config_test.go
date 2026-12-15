package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/anyproto/any-sync/net/secureservice"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetSecureService(t *testing.T) {
	t.Run("default config forces requireClientAuth", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.yml")
		require.NoError(t, os.WriteFile(path, []byte("{}\n"), 0600))

		conf, err := NewFromFile(path)
		require.NoError(t, err)

		assert.Equal(t, secureservice.Config{
			RequireClientAuth: true,
		}, conf.GetSecureService())
	})

	t.Run("honors compatibleVersions and forces requireClientAuth when omitted", func(t *testing.T) {
		const raw = `secure:
  compatibleVersions: [12, 13, 14]
  enableQuicSni: true
`
		path := filepath.Join(t.TempDir(), "config.yml")
		require.NoError(t, os.WriteFile(path, []byte(raw), 0600))

		conf, err := NewFromFile(path)
		require.NoError(t, err)

		assert.Equal(t, secureservice.Config{
			RequireClientAuth:  true,
			CompatibleVersions: []uint32{12, 13, 14},
			EnableQuicSNI:      true,
		}, conf.GetSecureService())
	})

	t.Run("forces requireClientAuth even if false in yaml", func(t *testing.T) {
		const raw = `secure:
  requireClientAuth: false
  compatibleVersions: [13, 14]
`
		path := filepath.Join(t.TempDir(), "config.yml")
		require.NoError(t, os.WriteFile(path, []byte(raw), 0600))

		conf, err := NewFromFile(path)
		require.NoError(t, err)

		got := conf.GetSecureService()
		assert.True(t, got.RequireClientAuth)
		assert.Equal(t, []uint32{13, 14}, got.CompatibleVersions)
	})
}
