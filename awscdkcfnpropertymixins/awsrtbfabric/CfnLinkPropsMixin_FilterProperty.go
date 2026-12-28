package awsrtbfabric


// Describes the configuration of a filter.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rtbfabric as rtbfabric } from '@aws-cdk/cfn-property-mixins';
//   const filterProperty: rtbfabric.CfnLinkPropsMixin.FilterProperty = {
//     criteria: [{
//       path: 'path',
//       values: ['values'],
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-filter.html
//
type CfnLinkPropsMixin_FilterProperty struct {
	// Describes the criteria for a filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-filter.html#cfn-rtbfabric-link-filter-criteria
	//
	Criteria interface{} `field:"optional" json:"criteria" yaml:"criteria"`
}

