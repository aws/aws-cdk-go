package awsquicksight


// The symbol style for a line layer.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const geospatialLineSymbolStyleProperty: quicksight.CfnDashboardPropsMixin.GeospatialLineSymbolStyleProperty = {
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
//     lineWidth: {
//       lineWidth: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatiallinesymbolstyle.html
//
type CfnDashboardPropsMixin_GeospatialLineSymbolStyleProperty struct {
	// The color and opacity values for the fill color.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatiallinesymbolstyle.html#cfn-quicksight-dashboard-geospatiallinesymbolstyle-fillcolor
	//
	FillColor interface{} `field:"optional" json:"fillColor" yaml:"fillColor"`
	// The width value for a line.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatiallinesymbolstyle.html#cfn-quicksight-dashboard-geospatiallinesymbolstyle-linewidth
	//
	LineWidth interface{} `field:"optional" json:"lineWidth" yaml:"lineWidth"`
}

