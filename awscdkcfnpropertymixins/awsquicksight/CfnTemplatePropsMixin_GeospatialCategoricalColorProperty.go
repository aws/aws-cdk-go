package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const geospatialCategoricalColorProperty: quicksight.CfnTemplatePropsMixin.GeospatialCategoricalColorProperty = {
//     categoryDataColors: [{
//       color: 'color',
//       dataValue: 'dataValue',
//     }],
//     defaultOpacity: 123,
//     nullDataSettings: {
//       symbolStyle: {
//         fillColor: 'fillColor',
//         strokeColor: 'strokeColor',
//         strokeWidth: 123,
//       },
//     },
//     nullDataVisibility: 'nullDataVisibility',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialcategoricalcolor.html
//
type CfnTemplatePropsMixin_GeospatialCategoricalColorProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialcategoricalcolor.html#cfn-quicksight-template-geospatialcategoricalcolor-categorydatacolors
	//
	CategoryDataColors interface{} `field:"optional" json:"categoryDataColors" yaml:"categoryDataColors"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialcategoricalcolor.html#cfn-quicksight-template-geospatialcategoricalcolor-defaultopacity
	//
	DefaultOpacity *float64 `field:"optional" json:"defaultOpacity" yaml:"defaultOpacity"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialcategoricalcolor.html#cfn-quicksight-template-geospatialcategoricalcolor-nulldatasettings
	//
	NullDataSettings interface{} `field:"optional" json:"nullDataSettings" yaml:"nullDataSettings"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-geospatialcategoricalcolor.html#cfn-quicksight-template-geospatialcategoricalcolor-nulldatavisibility
	//
	NullDataVisibility *string `field:"optional" json:"nullDataVisibility" yaml:"nullDataVisibility"`
}

