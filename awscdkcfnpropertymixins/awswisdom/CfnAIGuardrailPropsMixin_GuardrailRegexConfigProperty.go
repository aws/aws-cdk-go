package awswisdom


// A regex configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const guardrailRegexConfigProperty: wisdom.CfnAIGuardrailPropsMixin.GuardrailRegexConfigProperty = {
//     action: 'action',
//     description: 'description',
//     name: 'name',
//     pattern: 'pattern',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiguardrail-guardrailregexconfig.html
//
type CfnAIGuardrailPropsMixin_GuardrailRegexConfigProperty struct {
	// The action of the guardrail regex configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiguardrail-guardrailregexconfig.html#cfn-wisdom-aiguardrail-guardrailregexconfig-action
	//
	Action *string `field:"optional" json:"action" yaml:"action"`
	// The regex description.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiguardrail-guardrailregexconfig.html#cfn-wisdom-aiguardrail-guardrailregexconfig-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// A regex configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiguardrail-guardrailregexconfig.html#cfn-wisdom-aiguardrail-guardrailregexconfig-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The regex pattern.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiguardrail-guardrailregexconfig.html#cfn-wisdom-aiguardrail-guardrailregexconfig-pattern
	//
	Pattern *string `field:"optional" json:"pattern" yaml:"pattern"`
}

