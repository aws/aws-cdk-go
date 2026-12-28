package awsquicksight


// The visual display options for the visual palette.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const visualPaletteProperty: quicksight.CfnAnalysisPropsMixin.VisualPaletteProperty = {
//     chartColor: 'chartColor',
//     colorMap: [{
//       color: 'color',
//       element: {
//         dataPathType: {
//           pivotTableDataPathType: 'pivotTableDataPathType',
//         },
//         fieldId: 'fieldId',
//         fieldValue: 'fieldValue',
//       },
//       timeGranularity: 'timeGranularity',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-visualpalette.html
//
type CfnAnalysisPropsMixin_VisualPaletteProperty struct {
	// The chart color options for the visual palette.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-visualpalette.html#cfn-quicksight-analysis-visualpalette-chartcolor
	//
	ChartColor *string `field:"optional" json:"chartColor" yaml:"chartColor"`
	// The color map options for the visual palette.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-visualpalette.html#cfn-quicksight-analysis-visualpalette-colormap
	//
	ColorMap interface{} `field:"optional" json:"colorMap" yaml:"colorMap"`
}

