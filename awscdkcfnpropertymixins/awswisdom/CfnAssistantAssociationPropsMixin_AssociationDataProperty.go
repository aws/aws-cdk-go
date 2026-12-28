package awswisdom


// A union type that currently has a single argument, which is the knowledge base ID.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const associationDataProperty: wisdom.CfnAssistantAssociationPropsMixin.AssociationDataProperty = {
//     externalBedrockKnowledgeBaseConfig: {
//       accessRoleArn: 'accessRoleArn',
//       bedrockKnowledgeBaseArn: 'bedrockKnowledgeBaseArn',
//     },
//     knowledgeBaseId: 'knowledgeBaseId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-assistantassociation-associationdata.html
//
type CfnAssistantAssociationPropsMixin_AssociationDataProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-assistantassociation-associationdata.html#cfn-wisdom-assistantassociation-associationdata-externalbedrockknowledgebaseconfig
	//
	ExternalBedrockKnowledgeBaseConfig interface{} `field:"optional" json:"externalBedrockKnowledgeBaseConfig" yaml:"externalBedrockKnowledgeBaseConfig"`
	// The identifier of the knowledge base.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-assistantassociation-associationdata.html#cfn-wisdom-assistantassociation-associationdata-knowledgebaseid
	//
	KnowledgeBaseId *string `field:"optional" json:"knowledgeBaseId" yaml:"knowledgeBaseId"`
}

