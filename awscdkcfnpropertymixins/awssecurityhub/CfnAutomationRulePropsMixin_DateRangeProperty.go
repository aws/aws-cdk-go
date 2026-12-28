package awssecurityhub


// A date range for the date filter.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const dateRangeProperty: securityhub.CfnAutomationRulePropsMixin.DateRangeProperty = {
//     unit: 'unit',
//     value: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrule-daterange.html
//
type CfnAutomationRulePropsMixin_DateRangeProperty struct {
	// A date range unit for the date filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrule-daterange.html#cfn-securityhub-automationrule-daterange-unit
	//
	Unit *string `field:"optional" json:"unit" yaml:"unit"`
	// A date range value for the date filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrule-daterange.html#cfn-securityhub-automationrule-daterange-value
	//
	Value *float64 `field:"optional" json:"value" yaml:"value"`
}

