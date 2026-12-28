package awsmwaa


// The AWS IAM Identity Center (IdC) configuration for the environment.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_mwaa as mwaa } from '@aws-cdk/cfn-property-mixins';
//   const identityCenterConfigurationProperty: mwaa.CfnEnvironmentPropsMixin.IdentityCenterConfigurationProperty = {
//     identityStoreId: 'identityStoreId',
//     startUrl: 'startUrl',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mwaa-environment-identitycenterconfiguration.html
//
type CfnEnvironmentPropsMixin_IdentityCenterConfigurationProperty struct {
	// The ID of the AWS IAM Identity Center (IdC) identity store, either in the form d-xxxxxxxxxx or as a UUID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mwaa-environment-identitycenterconfiguration.html#cfn-mwaa-environment-identitycenterconfiguration-identitystoreid
	//
	IdentityStoreId *string `field:"optional" json:"identityStoreId" yaml:"identityStoreId"`
	// The AWS IAM Identity Center (IdC) access portal start URL.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-mwaa-environment-identitycenterconfiguration.html#cfn-mwaa-environment-identitycenterconfiguration-starturl
	//
	StartUrl *string `field:"optional" json:"startUrl" yaml:"startUrl"`
}

