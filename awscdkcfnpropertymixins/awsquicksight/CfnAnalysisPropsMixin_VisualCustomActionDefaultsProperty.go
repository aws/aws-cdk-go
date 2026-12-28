package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const visualCustomActionDefaultsProperty: quicksight.CfnAnalysisPropsMixin.VisualCustomActionDefaultsProperty = {
//     highlightOperation: {
//       trigger: 'trigger',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-visualcustomactiondefaults.html
//
type CfnAnalysisPropsMixin_VisualCustomActionDefaultsProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-visualcustomactiondefaults.html#cfn-quicksight-analysis-visualcustomactiondefaults-highlightoperation
	//
	HighlightOperation interface{} `field:"optional" json:"highlightOperation" yaml:"highlightOperation"`
}

