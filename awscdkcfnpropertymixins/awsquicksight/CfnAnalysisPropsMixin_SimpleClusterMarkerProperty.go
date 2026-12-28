package awsquicksight


// The simple cluster marker of the cluster marker.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const simpleClusterMarkerProperty: quicksight.CfnAnalysisPropsMixin.SimpleClusterMarkerProperty = {
//     color: 'color',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-simpleclustermarker.html
//
type CfnAnalysisPropsMixin_SimpleClusterMarkerProperty struct {
	// The color of the simple cluster marker.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-simpleclustermarker.html#cfn-quicksight-analysis-simpleclustermarker-color
	//
	Color *string `field:"optional" json:"color" yaml:"color"`
}

