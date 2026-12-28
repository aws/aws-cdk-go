package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const geospatialCircleSymbolStyleProperty: quicksight.CfnTemplatePropsMixin.GeospatialCircleSymbolStyleProperty = {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialcirclesymbolstyle.html
//
type CfnTemplatePropsMixin_GeospatialCircleSymbolStyleProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialcirclesymbolstyle.html#cfn-quicksight-template-geospatialcirclesymbolstyle-circleradius
	//
	CircleRadius interface{} `field:"optional" json:"circleRadius" yaml:"circleRadius"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialcirclesymbolstyle.html#cfn-quicksight-template-geospatialcirclesymbolstyle-fillcolor
	//
	FillColor interface{} `field:"optional" json:"fillColor" yaml:"fillColor"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialcirclesymbolstyle.html#cfn-quicksight-template-geospatialcirclesymbolstyle-strokecolor
	//
	StrokeColor interface{} `field:"optional" json:"strokeColor" yaml:"strokeColor"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialcirclesymbolstyle.html#cfn-quicksight-template-geospatialcirclesymbolstyle-strokewidth
	//
	StrokeWidth interface{} `field:"optional" json:"strokeWidth" yaml:"strokeWidth"`
}

