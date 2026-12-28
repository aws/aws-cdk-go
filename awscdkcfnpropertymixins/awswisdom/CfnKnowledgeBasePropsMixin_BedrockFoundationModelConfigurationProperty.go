package awswisdom


// The configuration of the Bedrock foundation model.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const bedrockFoundationModelConfigurationProperty: wisdom.CfnKnowledgeBasePropsMixin.BedrockFoundationModelConfigurationProperty = {
//     modelArn: 'modelArn',
//     parsingPrompt: {
//       parsingPromptText: 'parsingPromptText',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-knowledgebase-bedrockfoundationmodelconfiguration.html
//
type CfnKnowledgeBasePropsMixin_BedrockFoundationModelConfigurationProperty struct {
	// The model ARN of the Bedrock foundation model.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-knowledgebase-bedrockfoundationmodelconfiguration.html#cfn-wisdom-knowledgebase-bedrockfoundationmodelconfiguration-modelarn
	//
	ModelArn *string `field:"optional" json:"modelArn" yaml:"modelArn"`
	// The parsing prompt of the Bedrock foundation model configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-knowledgebase-bedrockfoundationmodelconfiguration.html#cfn-wisdom-knowledgebase-bedrockfoundationmodelconfiguration-parsingprompt
	//
	ParsingPrompt interface{} `field:"optional" json:"parsingPrompt" yaml:"parsingPrompt"`
}

