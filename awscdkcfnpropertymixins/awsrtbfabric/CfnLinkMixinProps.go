package awsrtbfabric

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnLinkPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rtbfabric as rtbfabric } from '@aws-cdk/cfn-property-mixins';
//   const cfnLinkMixinProps: rtbfabric.CfnLinkMixinProps = {
//     gatewayId: 'gatewayId',
//     httpResponderAllowed: false,
//     linkAttributes: {
//       customerProvidedId: 'customerProvidedId',
//       responderErrorMasking: [{
//         action: 'action',
//         httpCode: 'httpCode',
//         loggingTypes: ['loggingTypes'],
//         responseLoggingPercentage: 123,
//       }],
//     },
//     linkLogSettings: {
//       applicationLogs: {
//         linkApplicationLogSampling: {
//           errorLog: 123,
//           filterLog: 123,
//         },
//       },
//     },
//     moduleConfigurationList: [{
//       dependsOn: ['dependsOn'],
//       moduleParameters: {
//         noBid: {
//           passThroughPercentage: 123,
//           reason: 'reason',
//           reasonCode: 123,
//         },
//         openRtbAttribute: {
//           action: {
//             headerTag: {
//               name: 'name',
//               value: 'value',
//             },
//             noBid: {
//               noBidReasonCode: 123,
//             },
//           },
//           filterConfiguration: [{
//             criteria: [{
//               path: 'path',
//               values: ['values'],
//             }],
//           }],
//           filterType: 'filterType',
//           holdbackPercentage: 123,
//         },
//       },
//       name: 'name',
//       version: 'version',
//     }],
//     peerGatewayId: 'peerGatewayId',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-link.html
//
type CfnLinkMixinProps struct {
	// The unique identifier of the gateway.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-link.html#cfn-rtbfabric-link-gatewayid
	//
	GatewayId *string `field:"optional" json:"gatewayId" yaml:"gatewayId"`
	// Boolean to specify if an HTTP responder is allowed.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-link.html#cfn-rtbfabric-link-httpresponderallowed
	//
	HttpResponderAllowed interface{} `field:"optional" json:"httpResponderAllowed" yaml:"httpResponderAllowed"`
	// Attributes of the link.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-link.html#cfn-rtbfabric-link-linkattributes
	//
	LinkAttributes interface{} `field:"optional" json:"linkAttributes" yaml:"linkAttributes"`
	// Settings for the application logs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-link.html#cfn-rtbfabric-link-linklogsettings
	//
	LinkLogSettings interface{} `field:"optional" json:"linkLogSettings" yaml:"linkLogSettings"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-link.html#cfn-rtbfabric-link-moduleconfigurationlist
	//
	ModuleConfigurationList interface{} `field:"optional" json:"moduleConfigurationList" yaml:"moduleConfigurationList"`
	// The unique identifier of the peer gateway.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-link.html#cfn-rtbfabric-link-peergatewayid
	//
	PeerGatewayId *string `field:"optional" json:"peerGatewayId" yaml:"peerGatewayId"`
	// A map of the key-value pairs of the tag or tags to assign to the resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rtbfabric-link.html#cfn-rtbfabric-link-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

