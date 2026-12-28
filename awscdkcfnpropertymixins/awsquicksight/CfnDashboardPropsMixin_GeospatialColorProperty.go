package awsquicksight


// The visualization properties for solid, gradient, and categorical colors.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const geospatialColorProperty: quicksight.CfnDashboardPropsMixin.GeospatialColorProperty = {
//     categorical: {
//       categoryDataColors: [{
//         color: 'color',
//         dataValue: 'dataValue',
//       }],
//       defaultOpacity: 123,
//       nullDataSettings: {
//         symbolStyle: {
//           fillColor: 'fillColor',
//           strokeColor: 'strokeColor',
//           strokeWidth: 123,
//         },
//       },
//       nullDataVisibility: 'nullDataVisibility',
//     },
//     gradient: {
//       defaultOpacity: 123,
//       nullDataSettings: {
//         symbolStyle: {
//           fillColor: 'fillColor',
//           strokeColor: 'strokeColor',
//           strokeWidth: 123,
//         },
//       },
//       nullDataVisibility: 'nullDataVisibility',
//       stepColors: [{
//         color: 'color',
//         dataValue: 123,
//       }],
//     },
//     solid: {
//       color: 'color',
//       state: 'state',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatialcolor.html
//
type CfnDashboardPropsMixin_GeospatialColorProperty struct {
	// The visualization properties for the categorical color.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatialcolor.html#cfn-quicksight-dashboard-geospatialcolor-categorical
	//
	Categorical interface{} `field:"optional" json:"categorical" yaml:"categorical"`
	// The visualization properties for the gradient color.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatialcolor.html#cfn-quicksight-dashboard-geospatialcolor-gradient
	//
	Gradient interface{} `field:"optional" json:"gradient" yaml:"gradient"`
	// The visualization properties for the solid color.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatialcolor.html#cfn-quicksight-dashboard-geospatialcolor-solid
	//
	Solid interface{} `field:"optional" json:"solid" yaml:"solid"`
}

