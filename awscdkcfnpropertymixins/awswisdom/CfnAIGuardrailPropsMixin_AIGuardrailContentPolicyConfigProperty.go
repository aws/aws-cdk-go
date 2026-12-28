package awswisdom


// Content policy config for a guardrail.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const aIGuardrailContentPolicyConfigProperty: wisdom.CfnAIGuardrailPropsMixin.AIGuardrailContentPolicyConfigProperty = {
//     filtersConfig: [{
//       inputStrength: 'inputStrength',
//       outputStrength: 'outputStrength',
//       type: 'type',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiguardrail-aiguardrailcontentpolicyconfig.html
//
type CfnAIGuardrailPropsMixin_AIGuardrailContentPolicyConfigProperty struct {
	// List of content filter configurations in a content policy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiguardrail-aiguardrailcontentpolicyconfig.html#cfn-wisdom-aiguardrail-aiguardrailcontentpolicyconfig-filtersconfig
	//
	FiltersConfig interface{} `field:"optional" json:"filtersConfig" yaml:"filtersConfig"`
}

