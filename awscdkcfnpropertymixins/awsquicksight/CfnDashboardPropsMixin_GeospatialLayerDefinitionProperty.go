package awsquicksight


// The definition properties for a geospatial layer.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const geospatialLayerDefinitionProperty: quicksight.CfnDashboardPropsMixin.GeospatialLayerDefinitionProperty = {
//     lineLayer: {
//       style: {
//         lineSymbolStyle: {
//           fillColor: {
//             categorical: {
//               categoryDataColors: [{
//                 color: 'color',
//                 dataValue: 'dataValue',
//               }],
//               defaultOpacity: 123,
//               nullDataSettings: {
//                 symbolStyle: {
//                   fillColor: 'fillColor',
//                   strokeColor: 'strokeColor',
//                   strokeWidth: 123,
//                 },
//               },
//               nullDataVisibility: 'nullDataVisibility',
//             },
//             gradient: {
//               defaultOpacity: 123,
//               nullDataSettings: {
//                 symbolStyle: {
//                   fillColor: 'fillColor',
//                   strokeColor: 'strokeColor',
//                   strokeWidth: 123,
//                 },
//               },
//               nullDataVisibility: 'nullDataVisibility',
//               stepColors: [{
//                 color: 'color',
//                 dataValue: 123,
//               }],
//             },
//             solid: {
//               color: 'color',
//               state: 'state',
//             },
//           },
//           lineWidth: {
//             lineWidth: 123,
//           },
//         },
//       },
//     },
//     pointLayer: {
//       style: {
//         circleSymbolStyle: {
//           circleRadius: {
//             radius: 123,
//           },
//           fillColor: {
//             categorical: {
//               categoryDataColors: [{
//                 color: 'color',
//                 dataValue: 'dataValue',
//               }],
//               defaultOpacity: 123,
//               nullDataSettings: {
//                 symbolStyle: {
//                   fillColor: 'fillColor',
//                   strokeColor: 'strokeColor',
//                   strokeWidth: 123,
//                 },
//               },
//               nullDataVisibility: 'nullDataVisibility',
//             },
//             gradient: {
//               defaultOpacity: 123,
//               nullDataSettings: {
//                 symbolStyle: {
//                   fillColor: 'fillColor',
//                   strokeColor: 'strokeColor',
//                   strokeWidth: 123,
//                 },
//               },
//               nullDataVisibility: 'nullDataVisibility',
//               stepColors: [{
//                 color: 'color',
//                 dataValue: 123,
//               }],
//             },
//             solid: {
//               color: 'color',
//               state: 'state',
//             },
//           },
//           strokeColor: {
//             categorical: {
//               categoryDataColors: [{
//                 color: 'color',
//                 dataValue: 'dataValue',
//               }],
//               defaultOpacity: 123,
//               nullDataSettings: {
//                 symbolStyle: {
//                   fillColor: 'fillColor',
//                   strokeColor: 'strokeColor',
//                   strokeWidth: 123,
//                 },
//               },
//               nullDataVisibility: 'nullDataVisibility',
//             },
//             gradient: {
//               defaultOpacity: 123,
//               nullDataSettings: {
//                 symbolStyle: {
//                   fillColor: 'fillColor',
//                   strokeColor: 'strokeColor',
//                   strokeWidth: 123,
//                 },
//               },
//               nullDataVisibility: 'nullDataVisibility',
//               stepColors: [{
//                 color: 'color',
//                 dataValue: 123,
//               }],
//             },
//             solid: {
//               color: 'color',
//               state: 'state',
//             },
//           },
//           strokeWidth: {
//             lineWidth: 123,
//           },
//         },
//       },
//     },
//     polygonLayer: {
//       style: {
//         polygonSymbolStyle: {
//           fillColor: {
//             categorical: {
//               categoryDataColors: [{
//                 color: 'color',
//                 dataValue: 'dataValue',
//               }],
//               defaultOpacity: 123,
//               nullDataSettings: {
//                 symbolStyle: {
//                   fillColor: 'fillColor',
//                   strokeColor: 'strokeColor',
//                   strokeWidth: 123,
//                 },
//               },
//               nullDataVisibility: 'nullDataVisibility',
//             },
//             gradient: {
//               defaultOpacity: 123,
//               nullDataSettings: {
//                 symbolStyle: {
//                   fillColor: 'fillColor',
//                   strokeColor: 'strokeColor',
//                   strokeWidth: 123,
//                 },
//               },
//               nullDataVisibility: 'nullDataVisibility',
//               stepColors: [{
//                 color: 'color',
//                 dataValue: 123,
//               }],
//             },
//             solid: {
//               color: 'color',
//               state: 'state',
//             },
//           },
//           strokeColor: {
//             categorical: {
//               categoryDataColors: [{
//                 color: 'color',
//                 dataValue: 'dataValue',
//               }],
//               defaultOpacity: 123,
//               nullDataSettings: {
//                 symbolStyle: {
//                   fillColor: 'fillColor',
//                   strokeColor: 'strokeColor',
//                   strokeWidth: 123,
//                 },
//               },
//               nullDataVisibility: 'nullDataVisibility',
//             },
//             gradient: {
//               defaultOpacity: 123,
//               nullDataSettings: {
//                 symbolStyle: {
//                   fillColor: 'fillColor',
//                   strokeColor: 'strokeColor',
//                   strokeWidth: 123,
//                 },
//               },
//               nullDataVisibility: 'nullDataVisibility',
//               stepColors: [{
//                 color: 'color',
//                 dataValue: 123,
//               }],
//             },
//             solid: {
//               color: 'color',
//               state: 'state',
//             },
//           },
//           strokeWidth: {
//             lineWidth: 123,
//           },
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatiallayerdefinition.html
//
type CfnDashboardPropsMixin_GeospatialLayerDefinitionProperty struct {
	// The definition for a line layer.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatiallayerdefinition.html#cfn-quicksight-dashboard-geospatiallayerdefinition-linelayer
	//
	LineLayer interface{} `field:"optional" json:"lineLayer" yaml:"lineLayer"`
	// The definition for a point layer.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatiallayerdefinition.html#cfn-quicksight-dashboard-geospatiallayerdefinition-pointlayer
	//
	PointLayer interface{} `field:"optional" json:"pointLayer" yaml:"pointLayer"`
	// The definition for a polygon layer.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatiallayerdefinition.html#cfn-quicksight-dashboard-geospatiallayerdefinition-polygonlayer
	//
	PolygonLayer interface{} `field:"optional" json:"polygonLayer" yaml:"polygonLayer"`
}

