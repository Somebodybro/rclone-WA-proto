// Test Opendrive filesystem interface
package opendrive_test

import (
	"testing"

	"github.com/Somebodybro/rclone-WA-proto/backend/opendrive"
	"github.com/Somebodybro/rclone-WA-proto/fstest/fstests"
)

// TestIntegration runs integration tests against the remote
func TestIntegration(t *testing.T) {
	fstests.Run(t, &fstests.Opt{
		RemoteName: "TestOpenDrive:",
		NilObject:  (*opendrive.Object)(nil),
		ChunkedUpload: fstests.ChunkedUploadConfig{
			MinChunkSize: 1,
		},
	})
}
