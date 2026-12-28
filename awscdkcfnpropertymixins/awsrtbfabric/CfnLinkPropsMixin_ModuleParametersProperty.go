package awsrtbfabric


// Describes the parameters of a module.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rtbfabric as rtbfabric } from '@aws-cdk/cfn-property-mixins';
//   const moduleParametersProperty: rtbfabric.CfnLinkPropsMixin.ModuleParametersProperty = {
//     noBid: {
//       passThroughPercentage: 123,
//       reason: 'reason',
//       reasonCode: 123,
//     },
//     openRtbAttribute: {
//       action: {
//         headerTag: {
//           name: 'name',
//           value: 'value',
//         },
//         noBid: {
//           noBidReasonCode: 123,
//         },
//       },
//       filterConfiguration: [{
//         criteria: [{
//           path: 'path',
//           values: ['values'],
//         }],
//       }],
//       filterType: 'filterType',
//       holdbackPercentage: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-moduleparameters.html
//
type CfnLinkPropsMixin_ModuleParametersProperty struct {
	// Describes the parameters of a no bid module.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-moduleparameters.html#cfn-rtbfabric-link-moduleparameters-nobid
	//
	NoBid interface{} `field:"optional" json:"noBid" yaml:"noBid"`
	// Describes the parameters of an open RTB attribute module.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-moduleparameters.html#cfn-rtbfabric-link-moduleparameters-openrtbattribute
	//
	OpenRtbAttribute interface{} `field:"optional" json:"openRtbAttribute" yaml:"openRtbAttribute"`
}

