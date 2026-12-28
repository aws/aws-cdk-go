package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const visualHighlightOperationProperty: quicksight.CfnTemplatePropsMixin.VisualHighlightOperationProperty = {
//     trigger: 'trigger',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-visualhighlightoperation.html
//
type CfnTemplatePropsMixin_VisualHighlightOperationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-visualhighlightoperation.html#cfn-quicksight-template-visualhighlightoperation-trigger
	//
	Trigger *string `field:"optional" json:"trigger" yaml:"trigger"`
}

