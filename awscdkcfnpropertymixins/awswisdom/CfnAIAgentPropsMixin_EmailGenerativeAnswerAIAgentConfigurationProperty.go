package awswisdom


// Configuration settings for the EMAIL_GENERATIVE_ANSWER AI agent including prompts, locale, and knowledge base associations.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const emailGenerativeAnswerAIAgentConfigurationProperty: wisdom.CfnAIAgentPropsMixin.EmailGenerativeAnswerAIAgentConfigurationProperty = {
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
//     emailGenerativeAnswerAiPromptId: 'emailGenerativeAnswerAiPromptId',
//     emailQueryReformulationAiPromptId: 'emailQueryReformulationAiPromptId',
//     locale: 'locale',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-emailgenerativeansweraiagentconfiguration.html
//
type CfnAIAgentPropsMixin_EmailGenerativeAnswerAIAgentConfigurationProperty struct {
	// Configuration settings for knowledge base associations used by the email generative answer agent.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-emailgenerativeansweraiagentconfiguration.html#cfn-wisdom-aiagent-emailgenerativeansweraiagentconfiguration-associationconfigurations
	//
	AssociationConfigurations interface{} `field:"optional" json:"associationConfigurations" yaml:"associationConfigurations"`
	// The ID of the System AI prompt used for generating comprehensive knowledge-based answers from email queries.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-emailgenerativeansweraiagentconfiguration.html#cfn-wisdom-aiagent-emailgenerativeansweraiagentconfiguration-emailgenerativeansweraipromptid
	//
	EmailGenerativeAnswerAiPromptId *string `field:"optional" json:"emailGenerativeAnswerAiPromptId" yaml:"emailGenerativeAnswerAiPromptId"`
	// The ID of the System AI prompt used for reformulating email queries to optimize knowledge base search results.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-emailgenerativeansweraiagentconfiguration.html#cfn-wisdom-aiagent-emailgenerativeansweraiagentconfiguration-emailqueryreformulationaipromptid
	//
	EmailQueryReformulationAiPromptId *string `field:"optional" json:"emailQueryReformulationAiPromptId" yaml:"emailQueryReformulationAiPromptId"`
	// The locale setting for language-specific email processing and response generation (for example, en_US, es_ES).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-emailgenerativeansweraiagentconfiguration.html#cfn-wisdom-aiagent-emailgenerativeansweraiagentconfiguration-locale
	//
	Locale *string `field:"optional" json:"locale" yaml:"locale"`
}

