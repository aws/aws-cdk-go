package awsrtbfabric


// Describes the parameters of an open RTB attribute module.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rtbfabric as rtbfabric } from '@aws-cdk/cfn-property-mixins';
//   const openRtbAttributeModuleParametersProperty: rtbfabric.CfnLinkPropsMixin.OpenRtbAttributeModuleParametersProperty = {
//     action: {
//       headerTag: {
//         name: 'name',
//         value: 'value',
//       },
//       noBid: {
//         noBidReasonCode: 123,
//       },
//     },
//     filterConfiguration: [{
//       criteria: [{
//         path: 'path',
//         values: ['values'],
//       }],
//     }],
//     filterType: 'filterType',
//     holdbackPercentage: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-openrtbattributemoduleparameters.html
//
type CfnLinkPropsMixin_OpenRtbAttributeModuleParametersProperty struct {
	// Describes a bid action.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-openrtbattributemoduleparameters.html#cfn-rtbfabric-link-openrtbattributemoduleparameters-action
	//
	Action interface{} `field:"optional" json:"action" yaml:"action"`
	// Describes the configuration of a filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-openrtbattributemoduleparameters.html#cfn-rtbfabric-link-openrtbattributemoduleparameters-filterconfiguration
	//
	FilterConfiguration interface{} `field:"optional" json:"filterConfiguration" yaml:"filterConfiguration"`
	// The filter type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-openrtbattributemoduleparameters.html#cfn-rtbfabric-link-openrtbattributemoduleparameters-filtertype
	//
	FilterType *string `field:"optional" json:"filterType" yaml:"filterType"`
	// The hold back percentage.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-openrtbattributemoduleparameters.html#cfn-rtbfabric-link-openrtbattributemoduleparameters-holdbackpercentage
	//
	HoldbackPercentage *float64 `field:"optional" json:"holdbackPercentage" yaml:"holdbackPercentage"`
}

