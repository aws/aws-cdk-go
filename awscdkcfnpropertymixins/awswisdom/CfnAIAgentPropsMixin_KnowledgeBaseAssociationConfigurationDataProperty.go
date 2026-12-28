package awswisdom


// The data of the configuration for a `KNOWLEDGE_BASE` type Amazon Q in Connect Assistant Association.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const knowledgeBaseAssociationConfigurationDataProperty: wisdom.CfnAIAgentPropsMixin.KnowledgeBaseAssociationConfigurationDataProperty = {
//     contentTagFilter: {
//       andConditions: [{
//         key: 'key',
//         value: 'value',
//       }],
//       orConditions: [{
//         andConditions: [{
//           key: 'key',
//           value: 'value',
//         }],
//         tagCondition: {
//           key: 'key',
//           value: 'value',
//         },
//       }],
//       tagCondition: {
//         key: 'key',
//         value: 'value',
//       },
//     },
//     maxResults: 123,
//     overrideKnowledgeBaseSearchType: 'overrideKnowledgeBaseSearchType',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-knowledgebaseassociationconfigurationdata.html
//
type CfnAIAgentPropsMixin_KnowledgeBaseAssociationConfigurationDataProperty struct {
	// An object that can be used to specify Tag conditions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-knowledgebaseassociationconfigurationdata.html#cfn-wisdom-aiagent-knowledgebaseassociationconfigurationdata-contenttagfilter
	//
	ContentTagFilter interface{} `field:"optional" json:"contentTagFilter" yaml:"contentTagFilter"`
	// The maximum number of results to return per page.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-knowledgebaseassociationconfigurationdata.html#cfn-wisdom-aiagent-knowledgebaseassociationconfigurationdata-maxresults
	//
	MaxResults *float64 `field:"optional" json:"maxResults" yaml:"maxResults"`
	// The search type to be used against the Knowledge Base for this request.
	//
	// The values can be `SEMANTIC` which uses vector embeddings or `HYBRID` which use vector embeddings and raw text.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-knowledgebaseassociationconfigurationdata.html#cfn-wisdom-aiagent-knowledgebaseassociationconfigurationdata-overrideknowledgebasesearchtype
	//
	OverrideKnowledgeBaseSearchType *string `field:"optional" json:"overrideKnowledgeBaseSearchType" yaml:"overrideKnowledgeBaseSearchType"`
}

