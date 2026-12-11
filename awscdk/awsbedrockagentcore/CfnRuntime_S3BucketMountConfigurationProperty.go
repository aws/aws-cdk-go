package awsbedrockagentcore


// Configuration for mounting an S3 bucket into the session with Mountpoint for Amazon S3.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   s3BucketMountConfigurationProperty := &S3BucketMountConfigurationProperty{
//   	Bucket: jsii.String("bucket"),
//   	MountPath: jsii.String("mountPath"),
//
//   	// the properties below are optional
//   	Prefix: jsii.String("prefix"),
//   	S3BucketOwner: jsii.String("s3BucketOwner"),
//   	S3BucketRegion: jsii.String("s3BucketRegion"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-runtime-s3bucketmountconfiguration.html
//
type CfnRuntime_S3BucketMountConfigurationProperty struct {
	// Name of the S3 bucket to mount.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-runtime-s3bucketmountconfiguration.html#cfn-bedrockagentcore-runtime-s3bucketmountconfiguration-bucket
	//
	Bucket *string `field:"required" json:"bucket" yaml:"bucket"`
	// Mount path for filesystem configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-runtime-s3bucketmountconfiguration.html#cfn-bedrockagentcore-runtime-s3bucketmountconfiguration-mountpath
	//
	MountPath *string `field:"required" json:"mountPath" yaml:"mountPath"`
	// S3 key prefix to mount.
	//
	// A trailing / is added if missing. May contain the {runtimeSessionId} placeholder, which is replaced with the session ID; that session ID must be 33-256 letters, digits, - or _, starting with a letter or digit. If omitted, the whole bucket is mounted
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-runtime-s3bucketmountconfiguration.html#cfn-bedrockagentcore-runtime-s3bucketmountconfiguration-prefix
	//
	Prefix *string `field:"optional" json:"prefix" yaml:"prefix"`
	// AWS account ID of the expected bucket owner.
	//
	// Defaults to the runtime's account.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-runtime-s3bucketmountconfiguration.html#cfn-bedrockagentcore-runtime-s3bucketmountconfiguration-s3bucketowner
	//
	S3BucketOwner *string `field:"optional" json:"s3BucketOwner" yaml:"s3BucketOwner"`
	// Region of the S3 bucket.
	//
	// Defaults to the runtime's region.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-runtime-s3bucketmountconfiguration.html#cfn-bedrockagentcore-runtime-s3bucketmountconfiguration-s3bucketregion
	//
	S3BucketRegion *string `field:"optional" json:"s3BucketRegion" yaml:"s3BucketRegion"`
}

