package awssecurityhub


// One or more actions that AWS Security Hub CSPM takes when a finding matches the defined criteria of a rule.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const automationRulesActionProperty: securityhub.CfnAutomationRulePropsMixin.AutomationRulesActionProperty = {
//     findingFieldsUpdate: {
//       confidence: 123,
//       criticality: 123,
//       note: {
//         text: 'text',
//         updatedBy: 'updatedBy',
//       },
//       relatedFindings: [{
//         id: 'id',
//         productArn: 'productArn',
//       }],
//       severity: {
//         label: 'label',
//         normalized: 123,
//         product: 123,
//       },
//       types: ['types'],
//       userDefinedFields: {
//         userDefinedFieldsKey: 'userDefinedFields',
//       },
//       verificationState: 'verificationState',
//       workflow: {
//         status: 'status',
//       },
//     },
//     type: 'type',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrule-automationrulesaction.html
//
type CfnAutomationRulePropsMixin_AutomationRulesActionProperty struct {
	// Specifies that the automation rule action is an update to a finding field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrule-automationrulesaction.html#cfn-securityhub-automationrule-automationrulesaction-findingfieldsupdate
	//
	FindingFieldsUpdate interface{} `field:"optional" json:"findingFieldsUpdate" yaml:"findingFieldsUpdate"`
	// Specifies the type of action that Security Hub CSPM takes when a finding matches the defined criteria of a rule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrule-automationrulesaction.html#cfn-securityhub-automationrule-automationrulesaction-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

