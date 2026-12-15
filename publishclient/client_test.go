package publishclient

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUploadDir(t *testing.T) {
	t.Run("successful upload with clean tar trailer", func(t *testing.T) {
		dir := t.TempDir()
		content := "content1"
		file1 := filepath.Join(dir, "file1.txt")
		require.NoError(t, os.WriteFile(file1, []byte(content), 0644))

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, http.MethodPost, r.Method)
			assert.Equal(t, "application/x-tar", r.Header.Get("Content-Type"))

			rawBody, err := io.ReadAll(r.Body)
			require.NoError(t, err)
			require.GreaterOrEqual(t, len(rawBody), 1024)
			assert.Zero(t, len(rawBody)%512)
			assert.Equal(t, make([]byte, 1024), rawBody[len(rawBody)-1024:])

			tr := tar.NewReader(bytes.NewReader(rawBody))
			var files []string
			var fileContent []byte
			for {
				header, err := tr.Next()
				if errors.Is(err, io.EOF) {
					break
				}
				require.NoError(t, err)
				if !header.FileInfo().IsDir() {
					var buf bytes.Buffer
					_, err = io.Copy(&buf, tr)
					require.NoError(t, err)
					fileContent = buf.Bytes()
					files = append(files, header.Name)
				}
			}

			assert.ElementsMatch(t, []string{"file1.txt"}, files)
			assert.Equal(t, content, string(fileContent))
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		client := New()
		ctx := context.Background()
		err := client.UploadDir(ctx, server.URL, dir)
		require.NoError(t, err)
	})

	t.Run("malformed url does not leak goroutine", func(t *testing.T) {
		dir := t.TempDir()
		file1 := filepath.Join(dir, "large.bin")
		require.NoError(t, os.WriteFile(file1, bytes.Repeat([]byte("a"), 64*1024), 0644))

		baseline := runtime.NumGoroutine()
		client := New()
		for range 20 {
			err := client.UploadDir(context.Background(), "://malformed-url", dir)
			require.Error(t, err)
		}

		assert.LessOrEqual(t, runtime.NumGoroutine(), baseline)
	})

	t.Run("cancelled context", func(t *testing.T) {
		dir := t.TempDir()
		file1 := filepath.Join(dir, "file1.txt")
		require.NoError(t, os.WriteFile(file1, []byte("content1"), 0644))

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "request cancelled", http.StatusRequestTimeout)
		}))
		defer server.Close()

		client := New()
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		err := client.UploadDir(ctx, server.URL, dir)
		assert.Error(t, err)
	})

	t.Run("server responds with error", func(t *testing.T) {
		dir := t.TempDir()
		file1 := filepath.Join(dir, "file1.txt")
		require.NoError(t, os.WriteFile(file1, []byte("content1"), 0644))

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "internal error", http.StatusInternalServerError)
		}))
		defer server.Close()

		client := New()
		ctx := context.Background()
		err := client.UploadDir(ctx, server.URL, dir)
		assert.Error(t, err)
	})
}
