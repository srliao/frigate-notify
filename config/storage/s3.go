package storage

import (
	"github.com/0x2142/frigate-notify/models"
	"gocloud.dev/blob"
	_ "gocloud.dev/blob/s3blob"
)

func newS3(cfg models.AlertClipRemoteHostS3Config) (*blob.Bucket, error) {
	// Open the bucket
	bucket, err := blob.OpenBucket(ctx, bucketURL)
	if err != nil {
		return nil, err
	}

	// Return the bucket
	return bucket, nil
}
