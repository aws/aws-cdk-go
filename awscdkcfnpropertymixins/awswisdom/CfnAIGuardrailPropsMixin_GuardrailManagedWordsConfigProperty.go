package awswisdom


// A managed words config.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const guardrailManagedWordsConfigProperty: wisdom.CfnAIGuardrailPropsMixin.GuardrailManagedWordsConfigProperty = {
//     type: 'type',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiguardrail-guardrailmanagedwordsconfig.html
//
type CfnAIGuardrailPropsMixin_GuardrailManagedWordsConfigProperty struct {
	// The type of guardrail managed words.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiguardrail-guardrailmanagedwordsconfig.html#cfn-wisdom-aiguardrail-guardrailmanagedwordsconfig-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

