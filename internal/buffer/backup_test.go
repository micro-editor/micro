package buffer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/micro-editor/micro/v2/internal/config"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/encoding/htmlindex"
)

func TestRecoverBackupWithEncoding(t *testing.T) {
	oldConfigDir, oldStdin := config.ConfigDir, os.Stdin
	config.ConfigDir = t.TempDir()
	config.GlobalSettings["backup"] = true
	defer func() {
		config.ConfigDir, os.Stdin = oldConfigDir, oldStdin
		config.GlobalSettings["backup"] = false
		config.GlobalSettings["encoding"] = "utf-8"
	}()

	for _, encoding := range []string{"utf-8", "iso-8859-1", "utf-16le"} {
		t.Run(encoding, func(t *testing.T) {
			config.GlobalSettings["encoding"] = encoding
			path := filepath.Join(t.TempDir(), "file.txt")
			enc, err := htmlindex.Get(encoding)
			assert.NoError(t, err)
			content, err := enc.NewEncoder().String("café\nnaïve")
			assert.NoError(t, err)

			b := NewBufferFromString(content, path, BTDefault)
			assert.NoError(t, b.Backup())
			// drop it without closing, as in a crash, so the backup stays on disk
			OpenBuffers = OpenBuffers[:len(OpenBuffers)-1]

			r, w, err := os.Pipe()
			assert.NoError(t, err)
			defer r.Close()
			w.WriteString("r\n")
			w.Close()
			os.Stdin = r

			recovered := NewBufferFromString("", path, BTDefault)
			defer recovered.Close()
			assert.Equal(t, "café\nnaïve", string(recovered.Bytes()))
		})
	}
}
