package awssecurityhub


// Boolean filter for querying findings.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const booleanFilterProperty: securityhub.CfnAutomationRuleV2PropsMixin.BooleanFilterProperty = {
//     value: false,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-booleanfilter.html
//
type CfnAutomationRuleV2PropsMixin_BooleanFilterProperty struct {
	// The value of the boolean.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-booleanfilter.html#cfn-securityhub-automationrulev2-booleanfilter-value
	//
	Value interface{} `field:"optional" json:"value" yaml:"value"`
}

