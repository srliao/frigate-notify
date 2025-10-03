package storage

import (
	"fmt"

	"github.com/0x2142/frigate-notify/models"
	"gocloud.dev/blob"
)

var Blob *blob.Bucket

func Init(cfg models.AlertClipRemoteHost) error {
	var b *blob.Bucket
	var err error
	switch cfg.Provider {
	case "s3":
		b, err = newS3(cfg.S3Config)
		if err != nil {
			return fmt.Errorf("failed to connect to S3 bucket: %w", err)
		}
	default:
		return fmt.Errorf("unsupported remote host provider: %s", cfg.Provider)
	}
	if b == nil {
		return fmt.Errorf("unexpect nil bucket from remote host provider: %s", cfg.Provider)
	}
	Blob = b
	return nil
}
