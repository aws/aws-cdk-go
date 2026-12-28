package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const imageExtractionConfigurationProperty: quicksight.CfnKnowledgeBasePropsMixin.ImageExtractionConfigurationProperty = {
//     imageExtractionStatus: 'imageExtractionStatus',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-knowledgebase-imageextractionconfiguration.html
//
type CfnKnowledgeBasePropsMixin_ImageExtractionConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-knowledgebase-imageextractionconfiguration.html#cfn-quicksight-knowledgebase-imageextractionconfiguration-imageextractionstatus
	//
	ImageExtractionStatus *string `field:"optional" json:"imageExtractionStatus" yaml:"imageExtractionStatus"`
}

