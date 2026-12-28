package awssecurityhub


// Allows you to configure automated responses.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const automationRulesActionV2Property: securityhub.CfnAutomationRuleV2PropsMixin.AutomationRulesActionV2Property = {
//     externalIntegrationConfiguration: {
//       connectorArn: 'connectorArn',
//     },
//     findingFieldsUpdate: {
//       comment: 'comment',
//       severityId: 123,
//       statusId: 123,
//     },
//     type: 'type',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-automationrulesactionv2.html
//
type CfnAutomationRuleV2PropsMixin_AutomationRulesActionV2Property struct {
	// The settings for integrating automation rule actions with external systems or service.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-automationrulesactionv2.html#cfn-securityhub-automationrulev2-automationrulesactionv2-externalintegrationconfiguration
	//
	ExternalIntegrationConfiguration interface{} `field:"optional" json:"externalIntegrationConfiguration" yaml:"externalIntegrationConfiguration"`
	// Specifies that the automation rule action is an update to a finding field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-automationrulesactionv2.html#cfn-securityhub-automationrulev2-automationrulesactionv2-findingfieldsupdate
	//
	FindingFieldsUpdate interface{} `field:"optional" json:"findingFieldsUpdate" yaml:"findingFieldsUpdate"`
	// Specifies the type of action that Security Hub CSPM takes when a finding matches the defined criteria of a rule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrulev2-automationrulesactionv2.html#cfn-securityhub-automationrulev2-automationrulesactionv2-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

