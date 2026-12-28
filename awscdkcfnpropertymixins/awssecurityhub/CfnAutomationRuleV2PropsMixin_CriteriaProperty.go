package awssecurityhub


// The filtering type and configuration of the automation rule.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const criteriaProperty: securityhub.CfnAutomationRuleV2PropsMixin.CriteriaProperty = {
//     ocsfFindingCriteria: {
//       compositeFilters: [{
//         booleanFilters: [{
//           fieldName: 'fieldName',
//           filter: {
//             value: false,
//           },
//         }],
//         dateFilters: [{
//           fieldName: 'fieldName',
//           filter: {
//             dateRange: {
//               unit: 'unit',
//               value: 123,
//             },
//             end: 'end',
//             start: 'start',
//           },
//         }],
//         mapFilters: [{
//           fieldName: 'fieldName',
//           filter: {
//             comparison: 'comparison',
//             key: 'key',
//             value: 'value',
//           },
//         }],
//         numberFilters: [{
//           fieldName: 'fieldName',
//           filter: {
//             eq: 123,
//             gte: 123,
//             lte: 123,
//           },
//         }],
//         operator: 'operator',
//         stringFilters: [{
//           fieldName: 'fieldName',
//           filter: {
//             comparison: 'comparison',
//             value: 'value',
//           },
//         }],
//       }],
//       compositeOperator: 'compositeOperator',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-criteria.html
//
type CfnAutomationRuleV2PropsMixin_CriteriaProperty struct {
	// The filtering conditions that align with OCSF standards.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-criteria.html#cfn-securityhub-automationrulev2-criteria-ocsffindingcriteria
	//
	OcsfFindingCriteria interface{} `field:"optional" json:"ocsfFindingCriteria" yaml:"ocsfFindingCriteria"`
}

