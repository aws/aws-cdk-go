package awssam


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sam as sam } from '@aws-cdk/cfn-property-mixins';
//
//   declare const customStatements: any;
//   const authProperty: sam.CfnFunctionPropsMixin.AuthProperty = {
//     apiKeyRequired: false,
//     authorizationScopes: ['authorizationScopes'],
//     authorizer: 'authorizer',
//     resourcePolicy: {
//       awsAccountBlacklist: ['awsAccountBlacklist'],
//       awsAccountWhitelist: ['awsAccountWhitelist'],
//       customStatements: [customStatements],
//       intrinsicVpcBlacklist: ['intrinsicVpcBlacklist'],
//       intrinsicVpceBlacklist: ['intrinsicVpceBlacklist'],
//       intrinsicVpceWhitelist: ['intrinsicVpceWhitelist'],
//       intrinsicVpcWhitelist: ['intrinsicVpcWhitelist'],
//       ipRangeBlacklist: ['ipRangeBlacklist'],
//       ipRangeWhitelist: ['ipRangeWhitelist'],
//       sourceVpcBlacklist: ['sourceVpcBlacklist'],
//       sourceVpcWhitelist: ['sourceVpcWhitelist'],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-auth.html
//
type CfnFunctionPropsMixin_AuthProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-auth.html#cfn-serverless-function-auth-apikeyrequired
	//
	ApiKeyRequired interface{} `field:"optional" json:"apiKeyRequired" yaml:"apiKeyRequired"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-auth.html#cfn-serverless-function-auth-authorizationscopes
	//
	AuthorizationScopes *[]*string `field:"optional" json:"authorizationScopes" yaml:"authorizationScopes"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-auth.html#cfn-serverless-function-auth-authorizer
	//
	Authorizer *string `field:"optional" json:"authorizer" yaml:"authorizer"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-serverless-function-auth.html#cfn-serverless-function-auth-resourcepolicy
	//
	ResourcePolicy interface{} `field:"optional" json:"resourcePolicy" yaml:"resourcePolicy"`
}

