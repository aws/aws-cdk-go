package awssecurityhub


// Enables the creation of filtering criteria for security findings.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const compositeFilterProperty: securityhub.CfnAutomationRuleV2PropsMixin.CompositeFilterProperty = {
//     booleanFilters: [{
//       fieldName: 'fieldName',
//       filter: {
//         value: false,
//       },
//     }],
//     dateFilters: [{
//       fieldName: 'fieldName',
//       filter: {
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       },
//     }],
//     mapFilters: [{
//       fieldName: 'fieldName',
//       filter: {
//         comparison: 'comparison',
//         key: 'key',
//         value: 'value',
//       },
//     }],
//     numberFilters: [{
//       fieldName: 'fieldName',
//       filter: {
//         eq: 123,
//         gte: 123,
//         lte: 123,
//       },
//     }],
//     operator: 'operator',
//     stringFilters: [{
//       fieldName: 'fieldName',
//       filter: {
//         comparison: 'comparison',
//         value: 'value',
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-compositefilter.html
//
type CfnAutomationRuleV2PropsMixin_CompositeFilterProperty struct {
	// Enables filtering based on boolean field values.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-compositefilter.html#cfn-securityhub-automationrulev2-compositefilter-booleanfilters
	//
	BooleanFilters interface{} `field:"optional" json:"booleanFilters" yaml:"booleanFilters"`
	// Enables filtering based on date and timestamp fields.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-compositefilter.html#cfn-securityhub-automationrulev2-compositefilter-datefilters
	//
	DateFilters interface{} `field:"optional" json:"dateFilters" yaml:"dateFilters"`
	// Enables the creation of filtering criteria for security findings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-compositefilter.html#cfn-securityhub-automationrulev2-compositefilter-mapfilters
	//
	MapFilters interface{} `field:"optional" json:"mapFilters" yaml:"mapFilters"`
	// Enables filtering based on numerical field values.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-compositefilter.html#cfn-securityhub-automationrulev2-compositefilter-numberfilters
	//
	NumberFilters interface{} `field:"optional" json:"numberFilters" yaml:"numberFilters"`
	// The logical operator used to combine multiple filter conditions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-compositefilter.html#cfn-securityhub-automationrulev2-compositefilter-operator
	//
	Operator *string `field:"optional" json:"operator" yaml:"operator"`
	// Enables filtering based on string field values.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-compositefilter.html#cfn-securityhub-automationrulev2-compositefilter-stringfilters
	//
	StringFilters interface{} `field:"optional" json:"stringFilters" yaml:"stringFilters"`
}

