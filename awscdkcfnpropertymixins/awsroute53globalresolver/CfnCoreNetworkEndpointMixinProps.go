package awsroute53globalresolver

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnCoreNetworkEndpointPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_route53globalresolver as route53globalresolver } from '@aws-cdk/cfn-property-mixins';
//   const cfnCoreNetworkEndpointMixinProps: route53globalresolver.CfnCoreNetworkEndpointMixinProps = {
//     clientToken: 'clientToken',
//     coreNetworkArn: 'coreNetworkArn',
//     globalResolverId: 'globalResolverId',
//     ipAddresses: [{
//       dnsLabel: 'dnsLabel',
//       ipv4Address: 'ipv4Address',
//       ipv6Address: 'ipv6Address',
//       regions: ['regions'],
//       regionScope: 'regionScope',
//     }],
//     name: 'name',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53globalresolver-corenetworkendpoint.html
//
type CfnCoreNetworkEndpointMixinProps struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53globalresolver-corenetworkendpoint.html#cfn-route53globalresolver-corenetworkendpoint-clienttoken
	//
	ClientToken *string `field:"optional" json:"clientToken" yaml:"clientToken"`
	// The ARN of the AWS Cloud WAN core network to connect.
	//
	// The core network must be in the same account and AVAILABLE. A core network can have one core network endpoint.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53globalresolver-corenetworkendpoint.html#cfn-route53globalresolver-corenetworkendpoint-corenetworkarn
	//
	CoreNetworkArn *string `field:"optional" json:"coreNetworkArn" yaml:"coreNetworkArn"`
	// The ID of the Global Resolver to connect.
	//
	// A Global Resolver can have one core network endpoint.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53globalresolver-corenetworkendpoint.html#cfn-route53globalresolver-corenetworkendpoint-globalresolverid
	//
	GlobalResolverId *string `field:"optional" json:"globalResolverId" yaml:"globalResolverId"`
	// The private DNS IP addresses of the endpoint (1 to 5).
	//
	// Each IP address can appear once.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53globalresolver-corenetworkendpoint.html#cfn-route53globalresolver-corenetworkendpoint-ipaddresses
	//
	IpAddresses interface{} `field:"optional" json:"ipAddresses" yaml:"ipAddresses"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53globalresolver-corenetworkendpoint.html#cfn-route53globalresolver-corenetworkendpoint-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53globalresolver-corenetworkendpoint.html#cfn-route53globalresolver-corenetworkendpoint-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

