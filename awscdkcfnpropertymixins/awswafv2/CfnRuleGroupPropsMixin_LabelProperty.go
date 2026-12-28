package awswafv2


// A single label container.
//
// This is used as an element of a label array in `RuleLabels` inside a rule.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wafv2 as wafv2 } from '@aws-cdk/cfn-property-mixins';
//   const labelProperty: wafv2.CfnRuleGroupPropsMixin.LabelProperty = {
//     name: 'name',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-label.html
//
type CfnRuleGroupPropsMixin_LabelProperty struct {
	// The label string.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-label.html#cfn-wafv2-rulegroup-label-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
}

