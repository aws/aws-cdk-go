package awsagentregistry


// The settings of a skill source that the registry reads from Amazon S3.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   s3SourceConfigurationProperty := &S3SourceConfigurationProperty{
//   	BucketOwnerAccountId: jsii.String("bucketOwnerAccountId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-s3sourceconfiguration.html
//
type CfnRegistryRecordPropsMixin_S3SourceConfigurationProperty struct {
	// The ID of the AWS account that owns the source bucket.
	//
	// The registry checks that the bucket belongs to this account each time it reads the source. If you omit it for a source that uses an IAM role, the registry expects the bucket in the role's account. A source without a credential provider, which the registry reads as a public object, requires it.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-agentregistry-registryrecord-s3sourceconfiguration.html#cfn-agentregistry-registryrecord-s3sourceconfiguration-bucketowneraccountid
	//
	BucketOwnerAccountId *string `field:"optional" json:"bucketOwnerAccountId" yaml:"bucketOwnerAccountId"`
}

