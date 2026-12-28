package awswisdom

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnKnowledgeBasePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const cfnKnowledgeBaseMixinProps: wisdom.CfnKnowledgeBaseMixinProps = {
//     description: 'description',
//     knowledgeBaseType: 'knowledgeBaseType',
//     name: 'name',
//     renderingConfiguration: {
//       templateUri: 'templateUri',
//     },
//     serverSideEncryptionConfiguration: {
//       kmsKeyId: 'kmsKeyId',
//     },
//     sourceConfiguration: {
//       appIntegrations: {
//         appIntegrationArn: 'appIntegrationArn',
//         objectFields: ['objectFields'],
//       },
//       managedSourceConfiguration: {
//         webCrawlerConfiguration: {
//           crawlerLimits: {
//             rateLimit: 123,
//           },
//           exclusionFilters: ['exclusionFilters'],
//           inclusionFilters: ['inclusionFilters'],
//           scope: 'scope',
//           urlConfiguration: {
//             seedUrls: [{
//               url: 'url',
//             }],
//           },
//         },
//       },
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     vectorIngestionConfiguration: {
//       chunkingConfiguration: {
//         chunkingStrategy: 'chunkingStrategy',
//         fixedSizeChunkingConfiguration: {
//           maxTokens: 123,
//           overlapPercentage: 123,
//         },
//         hierarchicalChunkingConfiguration: {
//           levelConfigurations: [{
//             maxTokens: 123,
//           }],
//           overlapTokens: 123,
//         },
//         semanticChunkingConfiguration: {
//           breakpointPercentileThreshold: 123,
//           bufferSize: 123,
//           maxTokens: 123,
//         },
//       },
//       parsingConfiguration: {
//         bedrockFoundationModelConfiguration: {
//           modelArn: 'modelArn',
//           parsingPrompt: {
//             parsingPromptText: 'parsingPromptText',
//           },
//         },
//         parsingStrategy: 'parsingStrategy',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-knowledgebase.html
//
type CfnKnowledgeBaseMixinProps struct {
	// The description.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-knowledgebase.html#cfn-wisdom-knowledgebase-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The type of knowledge base.
	//
	// Only CUSTOM knowledge bases allow you to upload your own content. EXTERNAL knowledge bases support integrations with third-party systems whose content is synchronized automatically.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-knowledgebase.html#cfn-wisdom-knowledgebase-knowledgebasetype
	//
	KnowledgeBaseType *string `field:"optional" json:"knowledgeBaseType" yaml:"knowledgeBaseType"`
	// The name of the knowledge base.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-knowledgebase.html#cfn-wisdom-knowledgebase-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// Information about how to render the content.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-knowledgebase.html#cfn-wisdom-knowledgebase-renderingconfiguration
	//
	RenderingConfiguration interface{} `field:"optional" json:"renderingConfiguration" yaml:"renderingConfiguration"`
	// This customer managed key must have a policy that allows `kms:CreateGrant` and `kms:DescribeKey` permissions to the IAM identity using the key to invoke Wisdom.
	//
	// For more information about setting up a customer managed key for Wisdom, see [Enable Connect Customer Wisdom for your instance](https://docs.aws.amazon.com/connect/latest/adminguide/enable-wisdom.html) . For information about valid ID values, see [Key identifiers (KeyId)](https://docs.aws.amazon.com/kms/latest/developerguide/concepts.html#key-id) in the *AWS Key Management Service Developer Guide* .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-knowledgebase.html#cfn-wisdom-knowledgebase-serversideencryptionconfiguration
	//
	ServerSideEncryptionConfiguration interface{} `field:"optional" json:"serverSideEncryptionConfiguration" yaml:"serverSideEncryptionConfiguration"`
	// The source of the knowledge base content.
	//
	// Only set this argument for EXTERNAL or Managed knowledge bases.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-knowledgebase.html#cfn-wisdom-knowledgebase-sourceconfiguration
	//
	SourceConfiguration interface{} `field:"optional" json:"sourceConfiguration" yaml:"sourceConfiguration"`
	// The tags used to organize, track, or control access for this resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-knowledgebase.html#cfn-wisdom-knowledgebase-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// Contains details about how to ingest the documents in a data source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-knowledgebase.html#cfn-wisdom-knowledgebase-vectoringestionconfiguration
	//
	VectorIngestionConfiguration interface{} `field:"optional" json:"vectorIngestionConfiguration" yaml:"vectorIngestionConfiguration"`
}

