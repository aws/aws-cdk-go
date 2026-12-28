package awsses


// A number expression to match numeric conditions with integers from the incoming email.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const ruleNumberExpressionProperty: ses.CfnMailManagerRuleSetPropsMixin.RuleNumberExpressionProperty = {
//     evaluate: {
//       attribute: 'attribute',
//     },
//     operator: 'operator',
//     value: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-rulenumberexpression.html
//
type CfnMailManagerRuleSetPropsMixin_RuleNumberExpressionProperty struct {
	// The number to evaluate in a numeric condition expression.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-rulenumberexpression.html#cfn-ses-mailmanagerruleset-rulenumberexpression-evaluate
	//
	Evaluate interface{} `field:"optional" json:"evaluate" yaml:"evaluate"`
	// The operator for a numeric condition expression.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-rulenumberexpression.html#cfn-ses-mailmanagerruleset-rulenumberexpression-operator
	//
	Operator *string `field:"optional" json:"operator" yaml:"operator"`
	// The value to evaluate in a numeric condition expression.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-rulenumberexpression.html#cfn-ses-mailmanagerruleset-rulenumberexpression-value
	//
	Value *float64 `field:"optional" json:"value" yaml:"value"`
}

