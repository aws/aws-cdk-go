package awsquicksight


// The geospatial Line layer.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const geospatialLineLayerProperty: quicksight.CfnDashboardPropsMixin.GeospatialLineLayerProperty = {
//     style: {
//       lineSymbolStyle: {
//         fillColor: {
//           categorical: {
//             categoryDataColors: [{
//               color: 'color',
//               dataValue: 'dataValue',
//             }],
//             defaultOpacity: 123,
//             nullDataSettings: {
//               symbolStyle: {
//                 fillColor: 'fillColor',
//                 strokeColor: 'strokeColor',
//                 strokeWidth: 123,
//               },
//             },
//             nullDataVisibility: 'nullDataVisibility',
//           },
//           gradient: {
//             defaultOpacity: 123,
//             nullDataSettings: {
//               symbolStyle: {
//                 fillColor: 'fillColor',
//                 strokeColor: 'strokeColor',
//                 strokeWidth: 123,
//               },
//             },
//             nullDataVisibility: 'nullDataVisibility',
//             stepColors: [{
//               color: 'color',
//               dataValue: 123,
//             }],
//           },
//           solid: {
//             color: 'color',
//             state: 'state',
//           },
//         },
//         lineWidth: {
//           lineWidth: 123,
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatiallinelayer.html
//
type CfnDashboardPropsMixin_GeospatialLineLayerProperty struct {
	// The visualization style for a line layer.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatiallinelayer.html#cfn-quicksight-dashboard-geospatiallinelayer-style
	//
	Style interface{} `field:"optional" json:"style" yaml:"style"`
}

