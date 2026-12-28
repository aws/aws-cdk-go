package awswisdom


// Instructions for interpreting the contents of a document.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const parsingPromptProperty: wisdom.CfnKnowledgeBasePropsMixin.ParsingPromptProperty = {
//     parsingPromptText: 'parsingPromptText',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-knowledgebase-parsingprompt.html
//
type CfnKnowledgeBasePropsMixin_ParsingPromptProperty struct {
	// Instructions for interpreting the contents of a document.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-knowledgebase-parsingprompt.html#cfn-wisdom-knowledgebase-parsingprompt-parsingprompttext
	//
	ParsingPromptText *string `field:"optional" json:"parsingPromptText" yaml:"parsingPromptText"`
}

