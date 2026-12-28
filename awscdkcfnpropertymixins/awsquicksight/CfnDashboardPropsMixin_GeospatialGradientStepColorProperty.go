package awsquicksight


// The gradient step color for a single step.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const geospatialGradientStepColorProperty: quicksight.CfnDashboardPropsMixin.GeospatialGradientStepColorProperty = {
//     color: 'color',
//     dataValue: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatialgradientstepcolor.html
//
type CfnDashboardPropsMixin_GeospatialGradientStepColorProperty struct {
	// The color and opacity values for the gradient step color.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatialgradientstepcolor.html#cfn-quicksight-dashboard-geospatialgradientstepcolor-color
	//
	Color *string `field:"optional" json:"color" yaml:"color"`
	// The data value for the gradient step color.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatialgradientstepcolor.html#cfn-quicksight-dashboard-geospatialgradientstepcolor-datavalue
	//
	// Default: - 0.
	//
	DataValue *float64 `field:"optional" json:"dataValue" yaml:"dataValue"`
}

