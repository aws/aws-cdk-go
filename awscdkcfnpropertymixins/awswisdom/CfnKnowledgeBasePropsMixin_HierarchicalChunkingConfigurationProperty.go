package awswisdom


// Settings for hierarchical document chunking for a data source.
//
// Hierarchical chunking splits documents into layers of chunks where the first layer contains large chunks, and the second layer contains smaller chunks derived from the first layer.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const hierarchicalChunkingConfigurationProperty: wisdom.CfnKnowledgeBasePropsMixin.HierarchicalChunkingConfigurationProperty = {
//     levelConfigurations: [{
//       maxTokens: 123,
//     }],
//     overlapTokens: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-knowledgebase-hierarchicalchunkingconfiguration.html
//
type CfnKnowledgeBasePropsMixin_HierarchicalChunkingConfigurationProperty struct {
	// Token settings for each layer.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-knowledgebase-hierarchicalchunkingconfiguration.html#cfn-wisdom-knowledgebase-hierarchicalchunkingconfiguration-levelconfigurations
	//
	LevelConfigurations interface{} `field:"optional" json:"levelConfigurations" yaml:"levelConfigurations"`
	// The number of tokens to repeat across chunks in the same layer.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-knowledgebase-hierarchicalchunkingconfiguration.html#cfn-wisdom-knowledgebase-hierarchicalchunkingconfiguration-overlaptokens
	//
	OverlapTokens *float64 `field:"optional" json:"overlapTokens" yaml:"overlapTokens"`
}

