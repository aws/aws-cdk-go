package awswisdom


// Configuration settings for the EMAIL_RESPONSE AI agent including prompts, locale, and knowledge base associations.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const emailResponseAIAgentConfigurationProperty: wisdom.CfnAIAgentPropsMixin.EmailResponseAIAgentConfigurationProperty = {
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
//     emailQueryReformulationAiPromptId: 'emailQueryReformulationAiPromptId',
//     emailResponseAiPromptId: 'emailResponseAiPromptId',
//     locale: 'locale',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-emailresponseaiagentconfiguration.html
//
type CfnAIAgentPropsMixin_EmailResponseAIAgentConfigurationProperty struct {
	// Configuration settings for knowledge base associations used by the email response agent.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-emailresponseaiagentconfiguration.html#cfn-wisdom-aiagent-emailresponseaiagentconfiguration-associationconfigurations
	//
	AssociationConfigurations interface{} `field:"optional" json:"associationConfigurations" yaml:"associationConfigurations"`
	// The ID of the System AI prompt used for reformulating email queries to optimize knowledge base search for response generation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-emailresponseaiagentconfiguration.html#cfn-wisdom-aiagent-emailresponseaiagentconfiguration-emailqueryreformulationaipromptid
	//
	EmailQueryReformulationAiPromptId *string `field:"optional" json:"emailQueryReformulationAiPromptId" yaml:"emailQueryReformulationAiPromptId"`
	// The ID of the System AI prompt used for generating professional email responses based on knowledge base content.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-emailresponseaiagentconfiguration.html#cfn-wisdom-aiagent-emailresponseaiagentconfiguration-emailresponseaipromptid
	//
	EmailResponseAiPromptId *string `field:"optional" json:"emailResponseAiPromptId" yaml:"emailResponseAiPromptId"`
	// The locale setting for language-specific email response generation (for example, en_US, es_ES).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-emailresponseaiagentconfiguration.html#cfn-wisdom-aiagent-emailresponseaiagentconfiguration-locale
	//
	Locale *string `field:"optional" json:"locale" yaml:"locale"`
}

