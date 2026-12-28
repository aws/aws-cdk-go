package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const geospatialColorProperty: quicksight.CfnTemplatePropsMixin.GeospatialColorProperty = {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialcolor.html
//
type CfnTemplatePropsMixin_GeospatialColorProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialcolor.html#cfn-quicksight-template-geospatialcolor-categorical
	//
	Categorical interface{} `field:"optional" json:"categorical" yaml:"categorical"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialcolor.html#cfn-quicksight-template-geospatialcolor-gradient
	//
	Gradient interface{} `field:"optional" json:"gradient" yaml:"gradient"`
	// Describes the properties for a solid color.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialcolor.html#cfn-quicksight-template-geospatialcolor-solid
	//
	Solid interface{} `field:"optional" json:"solid" yaml:"solid"`
}

