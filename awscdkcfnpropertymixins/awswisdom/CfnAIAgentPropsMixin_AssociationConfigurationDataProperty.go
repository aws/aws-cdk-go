package awswisdom


// A typed union of the data of the configuration for an Amazon Q in Connect Assistant Association.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const associationConfigurationDataProperty: wisdom.CfnAIAgentPropsMixin.AssociationConfigurationDataProperty = {
//     knowledgeBaseAssociationConfigurationData: {
//       contentTagFilter: {
//         andConditions: [{
//           key: 'key',
//           value: 'value',
//         }],
//         orConditions: [{
//           andConditions: [{
//             key: 'key',
//             value: 'value',
//           }],
//           tagCondition: {
//             key: 'key',
//             value: 'value',
//           },
//         }],
//         tagCondition: {
//           key: 'key',
//           value: 'value',
//         },
//       },
//       maxResults: 123,
//       overrideKnowledgeBaseSearchType: 'overrideKnowledgeBaseSearchType',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-associationconfigurationdata.html
//
type CfnAIAgentPropsMixin_AssociationConfigurationDataProperty struct {
	// The data of the configuration for a `KNOWLEDGE_BASE` type Amazon Q in Connect Assistant Association.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-associationconfigurationdata.html#cfn-wisdom-aiagent-associationconfigurationdata-knowledgebaseassociationconfigurationdata
	//
	KnowledgeBaseAssociationConfigurationData interface{} `field:"optional" json:"knowledgeBaseAssociationConfigurationData" yaml:"knowledgeBaseAssociationConfigurationData"`
}

