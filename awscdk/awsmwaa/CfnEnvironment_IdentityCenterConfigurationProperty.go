package awsmwaa


// The AWS IAM Identity Center (IdC) configuration for the environment.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   identityCenterConfigurationProperty := &IdentityCenterConfigurationProperty{
//   	IdentityStoreId: jsii.String("identityStoreId"),
//   	StartUrl: jsii.String("startUrl"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mwaa-environment-identitycenterconfiguration.html
//
type CfnEnvironment_IdentityCenterConfigurationProperty struct {
	// The ID of the AWS IAM Identity Center (IdC) identity store, either in the form d-xxxxxxxxxx or as a UUID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mwaa-environment-identitycenterconfiguration.html#cfn-mwaa-environment-identitycenterconfiguration-identitystoreid
	//
	IdentityStoreId *string `field:"required" json:"identityStoreId" yaml:"identityStoreId"`
	// The AWS IAM Identity Center (IdC) access portal start URL.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mwaa-environment-identitycenterconfiguration.html#cfn-mwaa-environment-identitycenterconfiguration-starturl
	//
	StartUrl *string `field:"required" json:"startUrl" yaml:"startUrl"`
}

