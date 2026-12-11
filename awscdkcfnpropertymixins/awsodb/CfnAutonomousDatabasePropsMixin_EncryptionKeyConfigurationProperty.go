package awsodb


// The customer-managed encryption key configuration for the Autonomous Database.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   encryptionKeyConfigurationProperty := &EncryptionKeyConfigurationProperty{
//   	AwsEncryptionKey: &AwsEncryptionKeyConfigurationProperty{
//   		ExternalIdType: jsii.String("externalIdType"),
//   		IamRoleArn: jsii.String("iamRoleArn"),
//   		KmsKeyId: jsii.String("kmsKeyId"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-encryptionkeyconfiguration.html
//
type CfnAutonomousDatabasePropsMixin_EncryptionKeyConfigurationProperty struct {
	// The AWS KMS encryption key configuration for the Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-encryptionkeyconfiguration.html#cfn-odb-autonomousdatabase-encryptionkeyconfiguration-awsencryptionkey
	//
	AwsEncryptionKey interface{} `field:"optional" json:"awsEncryptionKey" yaml:"awsEncryptionKey"`
}

