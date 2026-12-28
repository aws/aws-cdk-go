package awssecurityhub


// Identifies the finding fields that the automation rule action updates when a finding matches the defined criteria.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const automationRulesFindingFieldsUpdateProperty: securityhub.CfnAutomationRulePropsMixin.AutomationRulesFindingFieldsUpdateProperty = {
//     confidence: 123,
//     criticality: 123,
//     note: {
//       text: 'text',
//       updatedBy: 'updatedBy',
//     },
//     relatedFindings: [{
//       id: 'id',
//       productArn: 'productArn',
//     }],
//     severity: {
//       label: 'label',
//       normalized: 123,
//       product: 123,
//     },
//     types: ['types'],
//     userDefinedFields: {
//       userDefinedFieldsKey: 'userDefinedFields',
//     },
//     verificationState: 'verificationState',
//     workflow: {
//       status: 'status',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrule-automationrulesfindingfieldsupdate.html
//
type CfnAutomationRulePropsMixin_AutomationRulesFindingFieldsUpdateProperty struct {
	// The rule action updates the `Confidence` field of a finding.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrule-automationrulesfindingfieldsupdate.html#cfn-securityhub-automationrule-automationrulesfindingfieldsupdate-confidence
	//
	Confidence *float64 `field:"optional" json:"confidence" yaml:"confidence"`
	// The rule action updates the `Criticality` field of a finding.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrule-automationrulesfindingfieldsupdate.html#cfn-securityhub-automationrule-automationrulesfindingfieldsupdate-criticality
	//
	Criticality *float64 `field:"optional" json:"criticality" yaml:"criticality"`
	// The rule action will update the `Note` field of a finding.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrule-automationrulesfindingfieldsupdate.html#cfn-securityhub-automationrule-automationrulesfindingfieldsupdate-note
	//
	Note interface{} `field:"optional" json:"note" yaml:"note"`
	// The rule action will update the `RelatedFindings` field of a finding.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrule-automationrulesfindingfieldsupdate.html#cfn-securityhub-automationrule-automationrulesfindingfieldsupdate-relatedfindings
	//
	RelatedFindings interface{} `field:"optional" json:"relatedFindings" yaml:"relatedFindings"`
	// The rule action will update the `Severity` field of a finding.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrule-automationrulesfindingfieldsupdate.html#cfn-securityhub-automationrule-automationrulesfindingfieldsupdate-severity
	//
	Severity interface{} `field:"optional" json:"severity" yaml:"severity"`
	// The rule action updates the `Types` field of a finding.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrule-automationrulesfindingfieldsupdate.html#cfn-securityhub-automationrule-automationrulesfindingfieldsupdate-types
	//
	Types *[]*string `field:"optional" json:"types" yaml:"types"`
	// The rule action updates the `UserDefinedFields` field of a finding.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrule-automationrulesfindingfieldsupdate.html#cfn-securityhub-automationrule-automationrulesfindingfieldsupdate-userdefinedfields
	//
	UserDefinedFields interface{} `field:"optional" json:"userDefinedFields" yaml:"userDefinedFields"`
	// The rule action updates the `VerificationState` field of a finding.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrule-automationrulesfindingfieldsupdate.html#cfn-securityhub-automationrule-automationrulesfindingfieldsupdate-verificationstate
	//
	VerificationState *string `field:"optional" json:"verificationState" yaml:"verificationState"`
	// The rule action will update the `Workflow` field of a finding.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-automationrule-automationrulesfindingfieldsupdate.html#cfn-securityhub-automationrule-automationrulesfindingfieldsupdate-workflow
	//
	Workflow interface{} `field:"optional" json:"workflow" yaml:"workflow"`
}

