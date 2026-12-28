package awsquicksight


// The simple cluster marker of the cluster marker.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const simpleClusterMarkerProperty: quicksight.CfnDashboardPropsMixin.SimpleClusterMarkerProperty = {
//     color: 'color',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-simpleclustermarker.html
//
type CfnDashboardPropsMixin_SimpleClusterMarkerProperty struct {
	// The color of the simple cluster marker.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-simpleclustermarker.html#cfn-quicksight-dashboard-simpleclustermarker-color
	//
	Color *string `field:"optional" json:"color" yaml:"color"`
}

