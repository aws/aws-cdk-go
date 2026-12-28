package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const geospatialGradientColorProperty: quicksight.CfnTemplatePropsMixin.GeospatialGradientColorProperty = {
//     defaultOpacity: 123,
//     nullDataSettings: {
//       symbolStyle: {
//         fillColor: 'fillColor',
//         strokeColor: 'strokeColor',
//         strokeWidth: 123,
//       },
//     },
//     nullDataVisibility: 'nullDataVisibility',
//     stepColors: [{
//       color: 'color',
//       dataValue: 123,
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialgradientcolor.html
//
type CfnTemplatePropsMixin_GeospatialGradientColorProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialgradientcolor.html#cfn-quicksight-template-geospatialgradientcolor-defaultopacity
	//
	DefaultOpacity *float64 `field:"optional" json:"defaultOpacity" yaml:"defaultOpacity"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialgradientcolor.html#cfn-quicksight-template-geospatialgradientcolor-nulldatasettings
	//
	NullDataSettings interface{} `field:"optional" json:"nullDataSettings" yaml:"nullDataSettings"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialgradientcolor.html#cfn-quicksight-template-geospatialgradientcolor-nulldatavisibility
	//
	NullDataVisibility *string `field:"optional" json:"nullDataVisibility" yaml:"nullDataVisibility"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialgradientcolor.html#cfn-quicksight-template-geospatialgradientcolor-stepcolors
	//
	StepColors interface{} `field:"optional" json:"stepColors" yaml:"stepColors"`
}

