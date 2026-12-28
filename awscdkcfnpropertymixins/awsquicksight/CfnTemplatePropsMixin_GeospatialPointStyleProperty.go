package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const geospatialPointStyleProperty: quicksight.CfnTemplatePropsMixin.GeospatialPointStyleProperty = {
//     circleSymbolStyle: {
//       circleRadius: {
//         radius: 123,
//       },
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialpointstyle.html
//
type CfnTemplatePropsMixin_GeospatialPointStyleProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialpointstyle.html#cfn-quicksight-template-geospatialpointstyle-circlesymbolstyle
	//
	CircleSymbolStyle interface{} `field:"optional" json:"circleSymbolStyle" yaml:"circleSymbolStyle"`
}

