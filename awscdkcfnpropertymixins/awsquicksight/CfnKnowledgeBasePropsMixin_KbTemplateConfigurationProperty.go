package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//
//   declare const template: any;
//   const kbTemplateConfigurationProperty: quicksight.CfnKnowledgeBasePropsMixin.KbTemplateConfigurationProperty = {
//     template: template,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-knowledgebase-kbtemplateconfiguration.html
//
type CfnKnowledgeBasePropsMixin_KbTemplateConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-knowledgebase-kbtemplateconfiguration.html#cfn-quicksight-knowledgebase-kbtemplateconfiguration-template
	//
	Template interface{} `field:"optional" json:"template" yaml:"template"`
}

