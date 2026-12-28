package awswafregional


// Properties for CfnSizeConstraintSetPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wafregional as wafregional } from '@aws-cdk/cfn-property-mixins';
//   const cfnSizeConstraintSetMixinProps: wafregional.CfnSizeConstraintSetMixinProps = {
//     name: 'name',
//     sizeConstraints: [{
//       comparisonOperator: 'comparisonOperator',
//       fieldToMatch: {
//         data: 'data',
//         type: 'type',
//       },
//       size: 123,
//       textTransformation: 'textTransformation',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wafregional-sizeconstraintset.html
//
type CfnSizeConstraintSetMixinProps struct {
	// The name, if any, of the `SizeConstraintSet` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wafregional-sizeconstraintset.html#cfn-wafregional-sizeconstraintset-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The size constraint and the part of the web request to check.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wafregional-sizeconstraintset.html#cfn-wafregional-sizeconstraintset-sizeconstraints
	//
	SizeConstraints interface{} `field:"optional" json:"sizeConstraints" yaml:"sizeConstraints"`
}

