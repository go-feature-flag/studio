package webui

import (
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFSIsRootedAtDist(t *testing.T) {
	_, err := fs.Stat(FS(), ".gitkeep")
	assert.NoError(t, err)
}
