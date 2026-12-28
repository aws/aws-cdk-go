package awsquicksight


// The properties for a circle symbol style.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const geospatialCircleSymbolStyleProperty: quicksight.CfnDashboardPropsMixin.GeospatialCircleSymbolStyleProperty = {
//     circleRadius: {
//       radius: 123,
//     },
//     fillColor: {
//       categorical: {
//         categoryDataColors: [{
//           color: 'color',
//           dataValue: 'dataValue',
//         }],
//         defaultOpacity: 123,
//         nullDataSettings: {
//           symbolStyle: {
//             fillColor: 'fillColor',
//             strokeColor: 'strokeColor',
//             strokeWidth: 123,
//           },
//         },
//         nullDataVisibility: 'nullDataVisibility',
//       },
//       gradient: {
//         defaultOpacity: 123,
//         nullDataSettings: {
//           symbolStyle: {
//             fillColor: 'fillColor',
//             strokeColor: 'strokeColor',
//             strokeWidth: 123,
//           },
//         },
//         nullDataVisibility: 'nullDataVisibility',
//         stepColors: [{
//           color: 'color',
//           dataValue: 123,
//         }],
//       },
//       solid: {
//         color: 'color',
//         state: 'state',
//       },
//     },
//     strokeColor: {
//       categorical: {
//         categoryDataColors: [{
//           color: 'color',
//           dataValue: 'dataValue',
//         }],
//         defaultOpacity: 123,
//         nullDataSettings: {
//           symbolStyle: {
//             fillColor: 'fillColor',
//             strokeColor: 'strokeColor',
//             strokeWidth: 123,
//           },
//         },
//         nullDataVisibility: 'nullDataVisibility',
//       },
//       gradient: {
//         defaultOpacity: 123,
//         nullDataSettings: {
//           symbolStyle: {
//             fillColor: 'fillColor',
//             strokeColor: 'strokeColor',
//             strokeWidth: 123,
//           },
//         },
//         nullDataVisibility: 'nullDataVisibility',
//         stepColors: [{
//           color: 'color',
//           dataValue: 123,
//         }],
//       },
//       solid: {
//         color: 'color',
//         state: 'state',
//       },
//     },
//     strokeWidth: {
//       lineWidth: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatialcirclesymbolstyle.html
//
type CfnDashboardPropsMixin_GeospatialCircleSymbolStyleProperty struct {
	// The radius of the circle.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatialcirclesymbolstyle.html#cfn-quicksight-dashboard-geospatialcirclesymbolstyle-circleradius
	//
	CircleRadius interface{} `field:"optional" json:"circleRadius" yaml:"circleRadius"`
	// The color and opacity values for the fill color.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatialcirclesymbolstyle.html#cfn-quicksight-dashboard-geospatialcirclesymbolstyle-fillcolor
	//
	FillColor interface{} `field:"optional" json:"fillColor" yaml:"fillColor"`
	// The color and opacity values for the stroke color.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatialcirclesymbolstyle.html#cfn-quicksight-dashboard-geospatialcirclesymbolstyle-strokecolor
	//
	StrokeColor interface{} `field:"optional" json:"strokeColor" yaml:"strokeColor"`
	// The width of the stroke (border).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatialcirclesymbolstyle.html#cfn-quicksight-dashboard-geospatialcirclesymbolstyle-strokewidth
	//
	StrokeWidth interface{} `field:"optional" json:"strokeWidth" yaml:"strokeWidth"`
}

