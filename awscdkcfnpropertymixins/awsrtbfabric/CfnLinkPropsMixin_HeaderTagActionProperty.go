package awsrtbfabric


// Describes the header tag for a bid action.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rtbfabric as rtbfabric } from '@aws-cdk/cfn-property-mixins';
//   const headerTagActionProperty: rtbfabric.CfnLinkPropsMixin.HeaderTagActionProperty = {
//     name: 'name',
//     value: 'value',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-headertagaction.html
//
type CfnLinkPropsMixin_HeaderTagActionProperty struct {
	// The name of the bid action.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-headertagaction.html#cfn-rtbfabric-link-headertagaction-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The value of the bid action.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rtbfabric-link-headertagaction.html#cfn-rtbfabric-link-headertagaction-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

