package awssecurityhub


// Specifies the filtering criteria for security findings using OCSF.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const ocsfFindingFiltersProperty: securityhub.CfnAutomationRuleV2PropsMixin.OcsfFindingFiltersProperty = {
//     compositeFilters: [{
//       booleanFilters: [{
//         fieldName: 'fieldName',
//         filter: {
//           value: false,
//         },
//       }],
//       dateFilters: [{
//         fieldName: 'fieldName',
//         filter: {
//           dateRange: {
//             unit: 'unit',
//             value: 123,
//           },
//           end: 'end',
//           start: 'start',
//         },
//       }],
//       mapFilters: [{
//         fieldName: 'fieldName',
//         filter: {
//           comparison: 'comparison',
//           key: 'key',
//           value: 'value',
//         },
//       }],
//       numberFilters: [{
//         fieldName: 'fieldName',
//         filter: {
//           eq: 123,
//           gte: 123,
//           lte: 123,
//         },
//       }],
//       operator: 'operator',
//       stringFilters: [{
//         fieldName: 'fieldName',
//         filter: {
//           comparison: 'comparison',
//           value: 'value',
//         },
//       }],
//     }],
//     compositeOperator: 'compositeOperator',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-ocsffindingfilters.html
//
type CfnAutomationRuleV2PropsMixin_OcsfFindingFiltersProperty struct {
	// Enables the creation of complex filtering conditions by combining filter criteria.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-ocsffindingfilters.html#cfn-securityhub-automationrulev2-ocsffindingfilters-compositefilters
	//
	CompositeFilters interface{} `field:"optional" json:"compositeFilters" yaml:"compositeFilters"`
	// The logical operators used to combine the filtering on multiple `CompositeFilters` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-ocsffindingfilters.html#cfn-securityhub-automationrulev2-ocsffindingfilters-compositeoperator
	//
	CompositeOperator *string `field:"optional" json:"compositeOperator" yaml:"compositeOperator"`
}

