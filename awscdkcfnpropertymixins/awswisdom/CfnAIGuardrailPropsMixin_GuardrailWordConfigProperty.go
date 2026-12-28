package awswisdom


// A custom word config.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const guardrailWordConfigProperty: wisdom.CfnAIGuardrailPropsMixin.GuardrailWordConfigProperty = {
//     text: 'text',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiguardrail-guardrailwordconfig.html
//
type CfnAIGuardrailPropsMixin_GuardrailWordConfigProperty struct {
	// The custom word text.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiguardrail-guardrailwordconfig.html#cfn-wisdom-aiguardrail-guardrailwordconfig-text
	//
	Text *string `field:"optional" json:"text" yaml:"text"`
}

