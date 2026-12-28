package awswafv2


// Specifies a single rule in a rule group whose action you want to override to `Count` .
//
// > Instead of this option, use `RuleActionOverrides` . It accepts any valid action setting, including `Count` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wafv2 as wafv2 } from '@aws-cdk/cfn-property-mixins';
//   const excludedRuleProperty: wafv2.CfnWebACLPropsMixin.ExcludedRuleProperty = {
//     name: 'name',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-excludedrule.html
//
type CfnWebACLPropsMixin_ExcludedRuleProperty struct {
	// The name of the rule whose action you want to override to `Count` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-excludedrule.html#cfn-wafv2-webacl-excludedrule-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
}

