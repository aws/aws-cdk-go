package awss3tables


// Specifies whether Storage Lens metrics are exported to S3 Tables in the account.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   storageLensTableDestinationProperty := &StorageLensTableDestinationProperty{
//   	IsEnabled: jsii.Boolean(false),
//
//   	// the properties below are optional
//   	Encryption: &EncryptionConfigurationProperty{
//   		SseAlgorithm: jsii.String("sseAlgorithm"),
//
//   		// the properties below are optional
//   		KmsKeyArn: jsii.String("kmsKeyArn"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-storagelenstabledestination.html
//
type CfnStorageLens_StorageLensTableDestinationProperty struct {
	// Indicates whether the S3 Tables export is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-storagelenstabledestination.html#cfn-s3tables-storagelens-storagelenstabledestination-isenabled
	//
	IsEnabled interface{} `field:"required" json:"isEnabled" yaml:"isEnabled"`
	// Specifies encryption settings for an export destination.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-storagelenstabledestination.html#cfn-s3tables-storagelens-storagelenstabledestination-encryption
	//
	Encryption interface{} `field:"optional" json:"encryption" yaml:"encryption"`
}

