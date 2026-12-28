package awssecurityhub


// Enables filtering of security findings based on string field values in OCSF.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const ocsfStringFilterProperty: securityhub.CfnAutomationRuleV2PropsMixin.OcsfStringFilterProperty = {
//     fieldName: 'fieldName',
//     filter: {
//       comparison: 'comparison',
//       value: 'value',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-ocsfstringfilter.html
//
type CfnAutomationRuleV2PropsMixin_OcsfStringFilterProperty struct {
	// The name of the field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-ocsfstringfilter.html#cfn-securityhub-automationrulev2-ocsfstringfilter-fieldname
	//
	FieldName *string `field:"optional" json:"fieldName" yaml:"fieldName"`
	// Enables filtering of security findings based on string field values in OCSF.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-ocsfstringfilter.html#cfn-securityhub-automationrulev2-ocsfstringfilter-filter
	//
	Filter interface{} `field:"optional" json:"filter" yaml:"filter"`
}

