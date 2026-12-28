package previewawslogs


// S3 Vended Logs Permissions version.
// Experimental.
type S3LogsDeliveryPermissionsVersion string

const (
	// V1 Permissions require s3:GetBucketAcl, s3:ListBucket, and s3:PutObject on the Delivery Destination Bucket.
	// Experimental.
	S3LogsDeliveryPermissionsVersion_V1 S3LogsDeliveryPermissionsVersion = "V1"
	// V2 Permissions only require s3:PutObject on the Delivery Destination Bucket.
	// Experimental.
	S3LogsDeliveryPermissionsVersion_V2 S3LogsDeliveryPermissionsVersion = "V2"
)

