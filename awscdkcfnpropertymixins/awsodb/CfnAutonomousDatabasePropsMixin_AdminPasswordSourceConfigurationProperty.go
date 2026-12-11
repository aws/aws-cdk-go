package awsodb


// The AWS Secrets Manager configuration for the ADMIN password.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   adminPasswordSourceConfigurationProperty := &AdminPasswordSourceConfigurationProperty{
//   	ExternalIdType: jsii.String("externalIdType"),
//   	IamRoleArn: jsii.String("iamRoleArn"),
//   	SecretArn: jsii.String("secretArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-adminpasswordsourceconfiguration.html
//
type CfnAutonomousDatabasePropsMixin_AdminPasswordSourceConfigurationProperty struct {
	// The type of external ID used for the role assumption.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-adminpasswordsourceconfiguration.html#cfn-odb-autonomousdatabase-adminpasswordsourceconfiguration-externalidtype
	//
	ExternalIdType *string `field:"optional" json:"externalIdType" yaml:"externalIdType"`
	// The ARN of the IAM role that grants access to the secret.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-adminpasswordsourceconfiguration.html#cfn-odb-autonomousdatabase-adminpasswordsourceconfiguration-iamrolearn
	//
	IamRoleArn *string `field:"optional" json:"iamRoleArn" yaml:"iamRoleArn"`
	// The ARN of the AWS Secrets Manager secret that contains the ADMIN password.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-adminpasswordsourceconfiguration.html#cfn-odb-autonomousdatabase-adminpasswordsourceconfiguration-secretarn
	//
	SecretArn *string `field:"optional" json:"secretArn" yaml:"secretArn"`
}

