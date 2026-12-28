package awsquicksight


// An object that contains information needed to create a data source connection that uses OAuth client credentials.
//
// This option is available for data source connections that are made with Snowflake and Starburst.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const oAuthParametersProperty: quicksight.CfnDataSourcePropsMixin.OAuthParametersProperty = {
//     identityProviderResourceUri: 'identityProviderResourceUri',
//     identityProviderVpcConnectionProperties: {
//       vpcConnectionArn: 'vpcConnectionArn',
//     },
//     oAuthScope: 'oAuthScope',
//     tokenProviderUrl: 'tokenProviderUrl',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-oauthparameters.html
//
type CfnDataSourcePropsMixin_OAuthParametersProperty struct {
	// The resource uri of the identity provider.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-oauthparameters.html#cfn-quicksight-datasource-oauthparameters-identityproviderresourceuri
	//
	IdentityProviderResourceUri *string `field:"optional" json:"identityProviderResourceUri" yaml:"identityProviderResourceUri"`
	// <p>VPC connection properties.</p>.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-oauthparameters.html#cfn-quicksight-datasource-oauthparameters-identityprovidervpcconnectionproperties
	//
	IdentityProviderVpcConnectionProperties interface{} `field:"optional" json:"identityProviderVpcConnectionProperties" yaml:"identityProviderVpcConnectionProperties"`
	// The OAuth scope.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-oauthparameters.html#cfn-quicksight-datasource-oauthparameters-oauthscope
	//
	OAuthScope *string `field:"optional" json:"oAuthScope" yaml:"oAuthScope"`
	// The token endpoint URL of the identity provider.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-oauthparameters.html#cfn-quicksight-datasource-oauthparameters-tokenproviderurl
	//
	TokenProviderUrl *string `field:"optional" json:"tokenProviderUrl" yaml:"tokenProviderUrl"`
}

