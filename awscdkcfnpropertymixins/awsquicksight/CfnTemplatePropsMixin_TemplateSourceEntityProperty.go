package awsquicksight


// The source entity of the template.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const templateSourceEntityProperty: quicksight.CfnTemplatePropsMixin.TemplateSourceEntityProperty = {
//     sourceAnalysis: {
//       arn: 'arn',
//       dataSetReferences: [{
//         dataSetArn: 'dataSetArn',
//         dataSetPlaceholder: 'dataSetPlaceholder',
//       }],
//       topicReferences: [{
//         topicArn: 'topicArn',
//         topicPlaceholder: 'topicPlaceholder',
//       }],
//     },
//     sourceTemplate: {
//       arn: 'arn',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-templatesourceentity.html
//
type CfnTemplatePropsMixin_TemplateSourceEntityProperty struct {
	// The source analysis, if it is based on an analysis.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-templatesourceentity.html#cfn-quicksight-template-templatesourceentity-sourceanalysis
	//
	SourceAnalysis interface{} `field:"optional" json:"sourceAnalysis" yaml:"sourceAnalysis"`
	// The source template, if it is based on an template.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-templatesourceentity.html#cfn-quicksight-template-templatesourceentity-sourcetemplate
	//
	SourceTemplate interface{} `field:"optional" json:"sourceTemplate" yaml:"sourceTemplate"`
}

