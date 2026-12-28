package awswisdom


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const caseSummarizationAIAgentConfigurationProperty: wisdom.CfnAIAgentPropsMixin.CaseSummarizationAIAgentConfigurationProperty = {
//     caseSummarizationAiGuardrailId: 'caseSummarizationAiGuardrailId',
//     caseSummarizationAiPromptId: 'caseSummarizationAiPromptId',
//     locale: 'locale',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-casesummarizationaiagentconfiguration.html
//
type CfnAIAgentPropsMixin_CaseSummarizationAIAgentConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-casesummarizationaiagentconfiguration.html#cfn-wisdom-aiagent-casesummarizationaiagentconfiguration-casesummarizationaiguardrailid
	//
	CaseSummarizationAiGuardrailId *string `field:"optional" json:"caseSummarizationAiGuardrailId" yaml:"caseSummarizationAiGuardrailId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-casesummarizationaiagentconfiguration.html#cfn-wisdom-aiagent-casesummarizationaiagentconfiguration-casesummarizationaipromptid
	//
	CaseSummarizationAiPromptId *string `field:"optional" json:"caseSummarizationAiPromptId" yaml:"caseSummarizationAiPromptId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-casesummarizationaiagentconfiguration.html#cfn-wisdom-aiagent-casesummarizationaiagentconfiguration-locale
	//
	Locale *string `field:"optional" json:"locale" yaml:"locale"`
}

