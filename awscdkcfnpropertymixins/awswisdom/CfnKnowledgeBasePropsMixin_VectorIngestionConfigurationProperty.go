package awswisdom


// Contains details about how to ingest the documents in a data source.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const vectorIngestionConfigurationProperty: wisdom.CfnKnowledgeBasePropsMixin.VectorIngestionConfigurationProperty = {
//     chunkingConfiguration: {
//       chunkingStrategy: 'chunkingStrategy',
//       fixedSizeChunkingConfiguration: {
//         maxTokens: 123,
//         overlapPercentage: 123,
//       },
//       hierarchicalChunkingConfiguration: {
//         levelConfigurations: [{
//           maxTokens: 123,
//         }],
//         overlapTokens: 123,
//       },
//       semanticChunkingConfiguration: {
//         breakpointPercentileThreshold: 123,
//         bufferSize: 123,
//         maxTokens: 123,
//       },
//     },
//     parsingConfiguration: {
//       bedrockFoundationModelConfiguration: {
//         modelArn: 'modelArn',
//         parsingPrompt: {
//           parsingPromptText: 'parsingPromptText',
//         },
//       },
//       parsingStrategy: 'parsingStrategy',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-knowledgebase-vectoringestionconfiguration.html
//
type CfnKnowledgeBasePropsMixin_VectorIngestionConfigurationProperty struct {
	// Details about how to chunk the documents in the data source.
	//
	// A chunk refers to an excerpt from a data source that is returned when the knowledge base that it belongs to is queried.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-knowledgebase-vectoringestionconfiguration.html#cfn-wisdom-knowledgebase-vectoringestionconfiguration-chunkingconfiguration
	//
	ChunkingConfiguration interface{} `field:"optional" json:"chunkingConfiguration" yaml:"chunkingConfiguration"`
	// A custom parser for data source documents.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-knowledgebase-vectoringestionconfiguration.html#cfn-wisdom-knowledgebase-vectoringestionconfiguration-parsingconfiguration
	//
	ParsingConfiguration interface{} `field:"optional" json:"parsingConfiguration" yaml:"parsingConfiguration"`
}

