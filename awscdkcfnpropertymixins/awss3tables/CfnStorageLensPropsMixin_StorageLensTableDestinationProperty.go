package awss3tables


// Specifies whether Storage Lens metrics are exported to S3 Tables in the account.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   storageLensTableDestinationProperty := &StorageLensTableDestinationProperty{
//   	Encryption: &EncryptionConfigurationProperty{
//   		KmsKeyArn: jsii.String("kmsKeyArn"),
//   		SseAlgorithm: jsii.String("sseAlgorithm"),
//   	},
//   	IsEnabled: jsii.Boolean(false),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-storagelenstabledestination.html
//
type CfnStorageLensPropsMixin_StorageLensTableDestinationProperty struct {
	// Specifies encryption settings for an export destination.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-storagelenstabledestination.html#cfn-s3tables-storagelens-storagelenstabledestination-encryption
	//
	Encryption interface{} `field:"optional" json:"encryption" yaml:"encryption"`
	// Indicates whether the S3 Tables export is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-storagelenstabledestination.html#cfn-s3tables-storagelens-storagelenstabledestination-isenabled
	//
	IsEnabled interface{} `field:"optional" json:"isEnabled" yaml:"isEnabled"`
}

