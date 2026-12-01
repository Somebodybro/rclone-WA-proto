package internxt_test

import (
	"testing"

	"github.com/Somebodybro/rclone-WA-proto/fs"
	"github.com/Somebodybro/rclone-WA-proto/fstest/fstests"
)

// TestIntegration runs integration tests against the remote
func TestIntegration(t *testing.T) {
	fstests.Run(t, &fstests.Opt{
		RemoteName: "TestInternxt:",
		ChunkedUpload: fstests.ChunkedUploadConfig{
			MinChunkSize:       100 * fs.Mebi,
			NeedMultipleChunks: true,
		},
	})
}
