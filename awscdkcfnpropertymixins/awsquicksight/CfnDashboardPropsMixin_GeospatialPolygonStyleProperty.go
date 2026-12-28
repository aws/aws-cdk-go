package awsquicksight


// The polygon style for a polygon layer.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const geospatialPolygonStyleProperty: quicksight.CfnDashboardPropsMixin.GeospatialPolygonStyleProperty = {
//     polygonSymbolStyle: {
//       fillColor: {
//         categorical: {
//           categoryDataColors: [{
//             color: 'color',
//             dataValue: 'dataValue',
//           }],
//           defaultOpacity: 123,
//           nullDataSettings: {
//             symbolStyle: {
//               fillColor: 'fillColor',
//               strokeColor: 'strokeColor',
//               strokeWidth: 123,
//             },
//           },
//           nullDataVisibility: 'nullDataVisibility',
//         },
//         gradient: {
//           defaultOpacity: 123,
//           nullDataSettings: {
//             symbolStyle: {
//               fillColor: 'fillColor',
//               strokeColor: 'strokeColor',
//               strokeWidth: 123,
//             },
//           },
//           nullDataVisibility: 'nullDataVisibility',
//           stepColors: [{
//             color: 'color',
//             dataValue: 123,
//           }],
//         },
//         solid: {
//           color: 'color',
//           state: 'state',
//         },
//       },
//       strokeColor: {
//         categorical: {
//           categoryDataColors: [{
//             color: 'color',
//             dataValue: 'dataValue',
//           }],
//           defaultOpacity: 123,
//           nullDataSettings: {
//             symbolStyle: {
//               fillColor: 'fillColor',
//               strokeColor: 'strokeColor',
//               strokeWidth: 123,
//             },
//           },
//           nullDataVisibility: 'nullDataVisibility',
//         },
//         gradient: {
//           defaultOpacity: 123,
//           nullDataSettings: {
//             symbolStyle: {
//               fillColor: 'fillColor',
//               strokeColor: 'strokeColor',
//               strokeWidth: 123,
//             },
//           },
//           nullDataVisibility: 'nullDataVisibility',
//           stepColors: [{
//             color: 'color',
//             dataValue: 123,
//           }],
//         },
//         solid: {
//           color: 'color',
//           state: 'state',
//         },
//       },
//       strokeWidth: {
//         lineWidth: 123,
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatialpolygonstyle.html
//
type CfnDashboardPropsMixin_GeospatialPolygonStyleProperty struct {
	// The polygon symbol style for a polygon layer.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-geospatialpolygonstyle.html#cfn-quicksight-dashboard-geospatialpolygonstyle-polygonsymbolstyle
	//
	PolygonSymbolStyle interface{} `field:"optional" json:"polygonSymbolStyle" yaml:"polygonSymbolStyle"`
}

