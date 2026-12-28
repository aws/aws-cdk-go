package awsquicksight


// The geospatial polygon layer.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const geospatialPolygonLayerProperty: quicksight.CfnDashboardPropsMixin.GeospatialPolygonLayerProperty = {
//     style: {
//       polygonSymbolStyle: {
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
//         strokeColor: {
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
//         strokeWidth: {
//           lineWidth: 123,
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatialpolygonlayer.html
//
type CfnDashboardPropsMixin_GeospatialPolygonLayerProperty struct {
	// The visualization style for a polygon layer.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatialpolygonlayer.html#cfn-quicksight-dashboard-geospatialpolygonlayer-style
	//
	Style interface{} `field:"optional" json:"style" yaml:"style"`
}

