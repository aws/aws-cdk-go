package awsodb


// The AWS KMS encryption key configuration for the Autonomous Database.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   awsEncryptionKeyConfigurationProperty := &AwsEncryptionKeyConfigurationProperty{
//   	ExternalIdType: jsii.String("externalIdType"),
//   	IamRoleArn: jsii.String("iamRoleArn"),
//   	KmsKeyId: jsii.String("kmsKeyId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-awsencryptionkeyconfiguration.html
//
type CfnAutonomousDatabasePropsMixin_AwsEncryptionKeyConfigurationProperty struct {
	// The type of external ID used for the role assumption.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-awsencryptionkeyconfiguration.html#cfn-odb-autonomousdatabase-awsencryptionkeyconfiguration-externalidtype
	//
	ExternalIdType *string `field:"optional" json:"externalIdType" yaml:"externalIdType"`
	// The ARN of the IAM role that grants access to the AWS KMS key.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-awsencryptionkeyconfiguration.html#cfn-odb-autonomousdatabase-awsencryptionkeyconfiguration-iamrolearn
	//
	IamRoleArn *string `field:"optional" json:"iamRoleArn" yaml:"iamRoleArn"`
	// The ID or ARN of the AWS KMS key.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-awsencryptionkeyconfiguration.html#cfn-odb-autonomousdatabase-awsencryptionkeyconfiguration-kmskeyid
	//
	KmsKeyId *string `field:"optional" json:"kmsKeyId" yaml:"kmsKeyId"`
}

