package awsassurance


// Identity store configuration for the environment.
//
// AWS Assurance creates and manages the IAM Identity Center application on the customer's behalf.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   identityStoreProperty := &IdentityStoreProperty{
//   	IdentityCenterRole: jsii.String("identityCenterRole"),
//   	InstanceArn: jsii.String("instanceArn"),
//
//   	// the properties below are optional
//   	ApplicationArn: jsii.String("applicationArn"),
//   	Region: jsii.String("region"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-assurance-environment-identitystore.html
//
type CfnEnvironment_IdentityStoreProperty struct {
	// IAM role assumed via Trusted Identity Propagation to vend credentials for Identity Center users.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-assurance-environment-identitystore.html#cfn-assurance-environment-identitystore-identitycenterrole
	//
	IdentityCenterRole *string `field:"required" json:"identityCenterRole" yaml:"identityCenterRole"`
	// ARN of the customer's IAM Identity Center instance.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-assurance-environment-identitystore.html#cfn-assurance-environment-identitystore-instancearn
	//
	InstanceArn *string `field:"required" json:"instanceArn" yaml:"instanceArn"`
	// ARN of the IAM Identity Center application created and managed by AWS Assurance.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-assurance-environment-identitystore.html#cfn-assurance-environment-identitystore-applicationarn
	//
	ApplicationArn *string `field:"optional" json:"applicationArn" yaml:"applicationArn"`
	// Region of the IAM Identity Center instance.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-assurance-environment-identitystore.html#cfn-assurance-environment-identitystore-region
	//
	Region *string `field:"optional" json:"region" yaml:"region"`
}

