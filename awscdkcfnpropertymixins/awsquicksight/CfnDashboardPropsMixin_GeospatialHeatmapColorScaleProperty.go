package awsquicksight


// The color scale specification for the heatmap point style.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const geospatialHeatmapColorScaleProperty: quicksight.CfnDashboardPropsMixin.GeospatialHeatmapColorScaleProperty = {
//     colors: [{
//       color: 'color',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatialheatmapcolorscale.html
//
type CfnDashboardPropsMixin_GeospatialHeatmapColorScaleProperty struct {
	// The list of colors to be used in heatmap point style.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatialheatmapcolorscale.html#cfn-quicksight-dashboard-geospatialheatmapcolorscale-colors
	//
	Colors interface{} `field:"optional" json:"colors" yaml:"colors"`
}

