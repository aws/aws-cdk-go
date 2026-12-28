package awsses


// A boolean expression to be used in a rule condition.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const ruleBooleanExpressionProperty: ses.CfnMailManagerRuleSetPropsMixin.RuleBooleanExpressionProperty = {
//     evaluate: {
//       analysis: {
//         analyzer: 'analyzer',
//         resultField: 'resultField',
//       },
//       attribute: 'attribute',
//       isInAddressList: {
//         addressLists: ['addressLists'],
//         attribute: 'attribute',
//       },
//     },
//     operator: 'operator',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-rulebooleanexpression.html
//
type CfnMailManagerRuleSetPropsMixin_RuleBooleanExpressionProperty struct {
	// The operand on which to perform a boolean condition operation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-rulebooleanexpression.html#cfn-ses-mailmanagerruleset-rulebooleanexpression-evaluate
	//
	Evaluate interface{} `field:"optional" json:"evaluate" yaml:"evaluate"`
	// The matching operator for a boolean condition expression.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-rulebooleanexpression.html#cfn-ses-mailmanagerruleset-rulebooleanexpression-operator
	//
	Operator *string `field:"optional" json:"operator" yaml:"operator"`
}

