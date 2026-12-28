package awswisdom


// Content filter configuration in content policy.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const guardrailContentFilterConfigProperty: wisdom.CfnAIGuardrailPropsMixin.GuardrailContentFilterConfigProperty = {
//     inputStrength: 'inputStrength',
//     outputStrength: 'outputStrength',
//     type: 'type',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiguardrail-guardrailcontentfilterconfig.html
//
type CfnAIGuardrailPropsMixin_GuardrailContentFilterConfigProperty struct {
	// The strength of the input for the guardrail content filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiguardrail-guardrailcontentfilterconfig.html#cfn-wisdom-aiguardrail-guardrailcontentfilterconfig-inputstrength
	//
	InputStrength *string `field:"optional" json:"inputStrength" yaml:"inputStrength"`
	// The output strength of the guardrail content filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiguardrail-guardrailcontentfilterconfig.html#cfn-wisdom-aiguardrail-guardrailcontentfilterconfig-outputstrength
	//
	OutputStrength *string `field:"optional" json:"outputStrength" yaml:"outputStrength"`
	// The type of the guardrail content filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiguardrail-guardrailcontentfilterconfig.html#cfn-wisdom-aiguardrail-guardrailcontentfilterconfig-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

