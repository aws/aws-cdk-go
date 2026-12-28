package awswafv2


// Specifies how AWS WAF should handle `Challenge` evaluations.
//
// This is available at the web ACL level and in each rule.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wafv2 as wafv2 } from '@aws-cdk/cfn-property-mixins';
//   const challengeConfigProperty: wafv2.CfnRuleGroupPropsMixin.ChallengeConfigProperty = {
//     immunityTimeProperty: {
//       immunityTime: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-challengeconfig.html
//
type CfnRuleGroupPropsMixin_ChallengeConfigProperty struct {
	// Determines how long a challenge timestamp in the token remains valid after the client successfully responds to a challenge.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wafv2-rulegroup-challengeconfig.html#cfn-wafv2-rulegroup-challengeconfig-immunitytimeproperty
	//
	ImmunityTimeProperty interface{} `field:"optional" json:"immunityTimeProperty" yaml:"immunityTimeProperty"`
}

