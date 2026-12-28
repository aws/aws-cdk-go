package awswafv2


// A single regular expression.
//
// This is used in a `RegexPatternSet` and also in the configuration for the AWS Managed Rules rule group `AWSManagedRulesAntiDDoSRuleSet` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wafv2 as wafv2 } from '@aws-cdk/cfn-property-mixins';
//   const regexProperty: wafv2.CfnWebACLPropsMixin.RegexProperty = {
//     regexString: 'regexString',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-regex.html
//
type CfnWebACLPropsMixin_RegexProperty struct {
	// The string representing the regular expression.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-webacl-regex.html#cfn-wafv2-webacl-regex-regexstring
	//
	RegexString *string `field:"optional" json:"regexString" yaml:"regexString"`
}

