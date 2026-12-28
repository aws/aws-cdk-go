package awssecurityhub


// Properties for CfnAutomationRulePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const cfnAutomationRuleMixinProps: securityhub.CfnAutomationRuleMixinProps = {
//     actions: [{
//       findingFieldsUpdate: {
//         confidence: 123,
//         criticality: 123,
//         note: {
//           text: 'text',
//           updatedBy: 'updatedBy',
//         },
//         relatedFindings: [{
//           id: 'id',
//           productArn: 'productArn',
//         }],
//         severity: {
//           label: 'label',
//           normalized: 123,
//           product: 123,
//         },
//         types: ['types'],
//         userDefinedFields: {
//           userDefinedFieldsKey: 'userDefinedFields',
//         },
//         verificationState: 'verificationState',
//         workflow: {
//           status: 'status',
//         },
//       },
//       type: 'type',
//     }],
//     criteria: {
//       awsAccountId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       companyName: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       complianceAssociatedStandardsId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       complianceSecurityControlId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       complianceStatus: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       confidence: [{
//         eq: 123,
//         gte: 123,
//         lte: 123,
//       }],
//       createdAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       criticality: [{
//         eq: 123,
//         gte: 123,
//         lte: 123,
//       }],
//       description: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       firstObservedAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       generatorId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       id: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       lastObservedAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       noteText: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       noteUpdatedAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       noteUpdatedBy: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       productArn: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       productName: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       recordState: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       relatedFindingsId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       relatedFindingsProductArn: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceDetailsOther: [{
//         comparison: 'comparison',
//         key: 'key',
//         value: 'value',
//       }],
//       resourceId: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourcePartition: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceRegion: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       resourceTags: [{
//         comparison: 'comparison',
//         key: 'key',
//         value: 'value',
//       }],
//       resourceType: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       severityLabel: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       sourceUrl: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       title: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       type: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       updatedAt: [{
//         dateRange: {
//           unit: 'unit',
//           value: 123,
//         },
//         end: 'end',
//         start: 'start',
//       }],
//       userDefinedFields: [{
//         comparison: 'comparison',
//         key: 'key',
//         value: 'value',
//       }],
//       verificationState: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//       workflowStatus: [{
//         comparison: 'comparison',
//         value: 'value',
//       }],
//     },
//     description: 'description',
//     isTerminal: false,
//     ruleName: 'ruleName',
//     ruleOrder: 123,
//     ruleStatus: 'ruleStatus',
//     tags: {
//       tagsKey: 'tags',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-automationrule.html
//
type CfnAutomationRuleMixinProps struct {
	// One or more actions to update finding fields if a finding matches the conditions specified in `Criteria` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-automationrule.html#cfn-securityhub-automationrule-actions
	//
	Actions interface{} `field:"optional" json:"actions" yaml:"actions"`
	// A set of [AWS Security Finding Format (ASFF)](https://docs.aws.amazon.com/securityhub/latest/userguide/securityhub-findings-format.html) finding field attributes and corresponding expected values that Security Hub CSPM uses to filter findings. If a rule is enabled and a finding matches the criteria specified in this parameter, Security Hub CSPM applies the rule action to the finding.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-automationrule.html#cfn-securityhub-automationrule-criteria
	//
	Criteria interface{} `field:"optional" json:"criteria" yaml:"criteria"`
	// A description of the rule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-automationrule.html#cfn-securityhub-automationrule-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Specifies whether a rule is the last to be applied with respect to a finding that matches the rule criteria.
	//
	// This is useful when a finding matches the criteria for multiple rules, and each rule has different actions. If a rule is terminal, Security Hub CSPM applies the rule action to a finding that matches the rule criteria and doesn't evaluate other rules for the finding. By default, a rule isn't terminal.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-automationrule.html#cfn-securityhub-automationrule-isterminal
	//
	IsTerminal interface{} `field:"optional" json:"isTerminal" yaml:"isTerminal"`
	// The name of the rule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-automationrule.html#cfn-securityhub-automationrule-rulename
	//
	RuleName *string `field:"optional" json:"ruleName" yaml:"ruleName"`
	// An integer ranging from 1 to 1000 that represents the order in which the rule action is applied to findings.
	//
	// Security Hub CSPM applies rules with lower values for this parameter first.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-automationrule.html#cfn-securityhub-automationrule-ruleorder
	//
	RuleOrder *float64 `field:"optional" json:"ruleOrder" yaml:"ruleOrder"`
	// Whether the rule is active after it is created.
	//
	// If this parameter is equal to `ENABLED` , Security Hub CSPM applies the rule to findings and finding updates after the rule is created.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-automationrule.html#cfn-securityhub-automationrule-rulestatus
	//
	RuleStatus *string `field:"optional" json:"ruleStatus" yaml:"ruleStatus"`
	// User-defined tags associated with an automation rule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-automationrule.html#cfn-securityhub-automationrule-tags
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

