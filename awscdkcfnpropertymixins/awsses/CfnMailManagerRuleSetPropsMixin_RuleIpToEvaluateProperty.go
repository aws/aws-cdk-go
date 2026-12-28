package awsses


// The IP address to evaluate for this condition.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const ruleIpToEvaluateProperty: ses.CfnMailManagerRuleSetPropsMixin.RuleIpToEvaluateProperty = {
//     attribute: 'attribute',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-ruleiptoevaluate.html
//
type CfnMailManagerRuleSetPropsMixin_RuleIpToEvaluateProperty struct {
	// The attribute of the email to evaluate.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-ruleiptoevaluate.html#cfn-ses-mailmanagerruleset-ruleiptoevaluate-attribute
	//
	Attribute *string `field:"optional" json:"attribute" yaml:"attribute"`
}

