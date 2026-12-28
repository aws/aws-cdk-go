package awssagemaker

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnWorkforcePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const cfnWorkforceMixinProps: sagemaker.CfnWorkforceMixinProps = {
//     cognitoConfig: {
//       clientId: 'clientId',
//       userPool: 'userPool',
//     },
//     ipAddressType: 'ipAddressType',
//     oidcConfig: {
//       authenticationRequestExtraParams: {
//         authenticationRequestExtraParamsKey: 'authenticationRequestExtraParams',
//       },
//       authorizationEndpoint: 'authorizationEndpoint',
//       clientId: 'clientId',
//       clientSecret: 'clientSecret',
//       issuer: 'issuer',
//       jwksUri: 'jwksUri',
//       logoutEndpoint: 'logoutEndpoint',
//       scope: 'scope',
//       tokenEndpoint: 'tokenEndpoint',
//       userInfoEndpoint: 'userInfoEndpoint',
//     },
//     sourceIpConfig: {
//       cidrs: ['cidrs'],
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     workforceName: 'workforceName',
//     workforceVpcConfig: {
//       securityGroupIds: ['securityGroupIds'],
//       subnets: ['subnets'],
//       vpcId: 'vpcId',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-workforce.html
//
type CfnWorkforceMixinProps struct {
	// The configuration of an Amazon Cognito workforce.
	//
	// A single Cognito workforce is created using and corresponds to a single Amazon Cognito user pool.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-workforce.html#cfn-sagemaker-workforce-cognitoconfig
	//
	CognitoConfig interface{} `field:"optional" json:"cognitoConfig" yaml:"cognitoConfig"`
	// The IP address type for the workforce.
	//
	// IPv4 only or dualstack (IPv4 and IPv6).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-workforce.html#cfn-sagemaker-workforce-ipaddresstype
	//
	IpAddressType *string `field:"optional" json:"ipAddressType" yaml:"ipAddressType"`
	// The configuration of an OIDC Identity Provider (IdP) private workforce.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-workforce.html#cfn-sagemaker-workforce-oidcconfig
	//
	OidcConfig interface{} `field:"optional" json:"oidcConfig" yaml:"oidcConfig"`
	// A list of IP address ranges used to access your training data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-workforce.html#cfn-sagemaker-workforce-sourceipconfig
	//
	SourceIpConfig interface{} `field:"optional" json:"sourceIpConfig" yaml:"sourceIpConfig"`
	// An array of key-value pairs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-workforce.html#cfn-sagemaker-workforce-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The name of the private workforce.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-workforce.html#cfn-sagemaker-workforce-workforcename
	//
	WorkforceName *string `field:"optional" json:"workforceName" yaml:"workforceName"`
	// The VPC configuration for the workforce.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-workforce.html#cfn-sagemaker-workforce-workforcevpcconfig
	//
	WorkforceVpcConfig interface{} `field:"optional" json:"workforceVpcConfig" yaml:"workforceVpcConfig"`
}

