package awssecurityhub


// Properties for CfnAutomationRuleV2PropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const cfnAutomationRuleV2MixinProps: securityhub.CfnAutomationRuleV2MixinProps = {
//     actions: [{
//       externalIntegrationConfiguration: {
//         connectorArn: 'connectorArn',
//       },
//       findingFieldsUpdate: {
//         comment: 'comment',
//         severityId: 123,
//         statusId: 123,
//       },
//       type: 'type',
//     }],
//     criteria: {
//       ocsfFindingCriteria: {
//         compositeFilters: [{
//           booleanFilters: [{
//             fieldName: 'fieldName',
//             filter: {
//               value: false,
//             },
//           }],
//           dateFilters: [{
//             fieldName: 'fieldName',
//             filter: {
//               dateRange: {
//                 unit: 'unit',
//                 value: 123,
//               },
//               end: 'end',
//               start: 'start',
//             },
//           }],
//           mapFilters: [{
//             fieldName: 'fieldName',
//             filter: {
//               comparison: 'comparison',
//               key: 'key',
//               value: 'value',
//             },
//           }],
//           numberFilters: [{
//             fieldName: 'fieldName',
//             filter: {
//               eq: 123,
//               gte: 123,
//               lte: 123,
//             },
//           }],
//           operator: 'operator',
//           stringFilters: [{
//             fieldName: 'fieldName',
//             filter: {
//               comparison: 'comparison',
//               value: 'value',
//             },
//           }],
//         }],
//         compositeOperator: 'compositeOperator',
//       },
//     },
//     description: 'description',
//     ruleName: 'ruleName',
//     ruleOrder: 123,
//     ruleStatus: 'ruleStatus',
//     tags: {
//       tagsKey: 'tags',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-automationrulev2.html
//
type CfnAutomationRuleV2MixinProps struct {
	// A list of actions to be performed when the rule criteria is met.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-automationrulev2.html#cfn-securityhub-automationrulev2-actions
	//
	Actions interface{} `field:"optional" json:"actions" yaml:"actions"`
	// The filtering type and configuration of the automation rule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-automationrulev2.html#cfn-securityhub-automationrulev2-criteria
	//
	Criteria interface{} `field:"optional" json:"criteria" yaml:"criteria"`
	// A description of the V2 automation rule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-automationrulev2.html#cfn-securityhub-automationrulev2-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The name of the V2 automation rule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-automationrulev2.html#cfn-securityhub-automationrulev2-rulename
	//
	RuleName *string `field:"optional" json:"ruleName" yaml:"ruleName"`
	// The value for the rule priority.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-automationrulev2.html#cfn-securityhub-automationrulev2-ruleorder
	//
	RuleOrder *float64 `field:"optional" json:"ruleOrder" yaml:"ruleOrder"`
	// The status of the V2 automation rule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-automationrulev2.html#cfn-securityhub-automationrulev2-rulestatus
	//
	RuleStatus *string `field:"optional" json:"ruleStatus" yaml:"ruleStatus"`
	// A list of key-value pairs associated with the V2 automation rule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-automationrulev2.html#cfn-securityhub-automationrulev2-tags
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

