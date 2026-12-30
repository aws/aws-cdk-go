package awss3tables


// Specifies the general purpose S3 bucket destination for the Storage Lens metrics export.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   s3BucketDestinationProperty := &S3BucketDestinationProperty{
//   	AccountId: jsii.String("accountId"),
//   	Arn: jsii.String("arn"),
//   	Encryption: &EncryptionConfigurationProperty{
//   		KmsKeyArn: jsii.String("kmsKeyArn"),
//   		SseAlgorithm: jsii.String("sseAlgorithm"),
//   	},
//   	Format: jsii.String("format"),
//   	OutputSchemaVersion: jsii.String("outputSchemaVersion"),
//   	Prefix: jsii.String("prefix"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-s3bucketdestination.html
//
type CfnStorageLensPropsMixin_S3BucketDestinationProperty struct {
	// The AWS account ID that owns the destination bucket.
	//
	// Must match the account that owns the Storage Lens configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-s3bucketdestination.html#cfn-s3tables-storagelens-s3bucketdestination-accountid
	//
	AccountId *string `field:"optional" json:"accountId" yaml:"accountId"`
	// The ARN of the destination bucket.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-s3bucketdestination.html#cfn-s3tables-storagelens-s3bucketdestination-arn
	//
	Arn *string `field:"optional" json:"arn" yaml:"arn"`
	// Specifies encryption settings for an export destination.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-s3bucketdestination.html#cfn-s3tables-storagelens-s3bucketdestination-encryption
	//
	Encryption interface{} `field:"optional" json:"encryption" yaml:"encryption"`
	// The export format.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-s3bucketdestination.html#cfn-s3tables-storagelens-s3bucketdestination-format
	//
	Format *string `field:"optional" json:"format" yaml:"format"`
	// The schema version of the export file.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-s3bucketdestination.html#cfn-s3tables-storagelens-s3bucketdestination-outputschemaversion
	//
	OutputSchemaVersion *string `field:"optional" json:"outputSchemaVersion" yaml:"outputSchemaVersion"`
	// The prefix under which the export is written.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-s3bucketdestination.html#cfn-s3tables-storagelens-s3bucketdestination-prefix
	//
	Prefix *string `field:"optional" json:"prefix" yaml:"prefix"`
}

