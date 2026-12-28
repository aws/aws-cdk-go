package awswisdom


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const noteTakingAIAgentConfigurationProperty: wisdom.CfnAIAgentPropsMixin.NoteTakingAIAgentConfigurationProperty = {
//     locale: 'locale',
//     noteTakingAiGuardrailId: 'noteTakingAiGuardrailId',
//     noteTakingAiPromptId: 'noteTakingAiPromptId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-notetakingaiagentconfiguration.html
//
type CfnAIAgentPropsMixin_NoteTakingAIAgentConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-notetakingaiagentconfiguration.html#cfn-wisdom-aiagent-notetakingaiagentconfiguration-locale
	//
	Locale *string `field:"optional" json:"locale" yaml:"locale"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-notetakingaiagentconfiguration.html#cfn-wisdom-aiagent-notetakingaiagentconfiguration-notetakingaiguardrailid
	//
	NoteTakingAiGuardrailId *string `field:"optional" json:"noteTakingAiGuardrailId" yaml:"noteTakingAiGuardrailId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-notetakingaiagentconfiguration.html#cfn-wisdom-aiagent-notetakingaiagentconfiguration-notetakingaipromptid
	//
	NoteTakingAiPromptId *string `field:"optional" json:"noteTakingAiPromptId" yaml:"noteTakingAiPromptId"`
}

