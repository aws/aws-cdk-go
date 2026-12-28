package awswisdom


// The configuration for AI Agents of type `MANUAL_SEARCH` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const manualSearchAIAgentConfigurationProperty: wisdom.CfnAIAgentPropsMixin.ManualSearchAIAgentConfigurationProperty = {
//     answerGenerationAiGuardrailId: 'answerGenerationAiGuardrailId',
//     answerGenerationAiPromptId: 'answerGenerationAiPromptId',
//     associationConfigurations: [{
//       associationConfigurationData: {
//         knowledgeBaseAssociationConfigurationData: {
//           contentTagFilter: {
//             andConditions: [{
//               key: 'key',
//               value: 'value',
//             }],
//             orConditions: [{
//               andConditions: [{
//                 key: 'key',
//                 value: 'value',
//               }],
//               tagCondition: {
//                 key: 'key',
//                 value: 'value',
//               },
//             }],
//             tagCondition: {
//               key: 'key',
//               value: 'value',
//             },
//           },
//           maxResults: 123,
//           overrideKnowledgeBaseSearchType: 'overrideKnowledgeBaseSearchType',
//         },
//       },
//       associationId: 'associationId',
//       associationType: 'associationType',
//     }],
//     locale: 'locale',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-manualsearchaiagentconfiguration.html
//
type CfnAIAgentPropsMixin_ManualSearchAIAgentConfigurationProperty struct {
	// The ID of the answer generation AI guardrail.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-manualsearchaiagentconfiguration.html#cfn-wisdom-aiagent-manualsearchaiagentconfiguration-answergenerationaiguardrailid
	//
	AnswerGenerationAiGuardrailId *string `field:"optional" json:"answerGenerationAiGuardrailId" yaml:"answerGenerationAiGuardrailId"`
	// The AI Prompt identifier for the Answer Generation prompt used by the `ANSWER_RECOMMENDATION` AI Agent.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-manualsearchaiagentconfiguration.html#cfn-wisdom-aiagent-manualsearchaiagentconfiguration-answergenerationaipromptid
	//
	AnswerGenerationAiPromptId *string `field:"optional" json:"answerGenerationAiPromptId" yaml:"answerGenerationAiPromptId"`
	// The association configurations for overriding behavior on this AI Agent.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-manualsearchaiagentconfiguration.html#cfn-wisdom-aiagent-manualsearchaiagentconfiguration-associationconfigurations
	//
	AssociationConfigurations interface{} `field:"optional" json:"associationConfigurations" yaml:"associationConfigurations"`
	// The locale to which specifies the language and region settings that determine the response language for [QueryAssistant](https://docs.aws.amazon.com/connect/latest/APIReference/API_amazon-q-connect_QueryAssistant.html) .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-manualsearchaiagentconfiguration.html#cfn-wisdom-aiagent-manualsearchaiagentconfiguration-locale
	//
	Locale *string `field:"optional" json:"locale" yaml:"locale"`
}

