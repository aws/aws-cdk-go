package awssecurityhub


// Enables filtering of security findings based on date and timestamp fields in OCSF.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const ocsfDateFilterProperty: securityhub.CfnAutomationRuleV2PropsMixin.OcsfDateFilterProperty = {
//     fieldName: 'fieldName',
//     filter: {
//       dateRange: {
//         unit: 'unit',
//         value: 123,
//       },
//       end: 'end',
//       start: 'start',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-ocsfdatefilter.html
//
type CfnAutomationRuleV2PropsMixin_OcsfDateFilterProperty struct {
	// The name of the field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-ocsfdatefilter.html#cfn-securityhub-automationrulev2-ocsfdatefilter-fieldname
	//
	FieldName *string `field:"optional" json:"fieldName" yaml:"fieldName"`
	// Enables filtering of security findings based on date and timestamp fields in OCSF.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-ocsfdatefilter.html#cfn-securityhub-automationrulev2-ocsfdatefilter-filter
	//
	Filter interface{} `field:"optional" json:"filter" yaml:"filter"`
}

