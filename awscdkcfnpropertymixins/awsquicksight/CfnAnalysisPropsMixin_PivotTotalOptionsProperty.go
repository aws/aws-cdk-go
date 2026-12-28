package awsquicksight


// The optional configuration of totals cells in a `PivotTableVisual` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const pivotTotalOptionsProperty: quicksight.CfnAnalysisPropsMixin.PivotTotalOptionsProperty = {
//     customLabel: 'customLabel',
//     metricHeaderCellStyle: {
//       backgroundColor: 'backgroundColor',
//       border: {
//         sideSpecificBorder: {
//           bottom: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//           innerHorizontal: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//           innerVertical: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//           left: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//           right: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//           top: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//         },
//         uniformBorder: {
//           color: 'color',
//           style: 'style',
//           thickness: 123,
//         },
//       },
//       fontConfiguration: {
//         fontColor: 'fontColor',
//         fontDecoration: 'fontDecoration',
//         fontFamily: 'fontFamily',
//         fontSize: {
//           absolute: 'absolute',
//           relative: 'relative',
//         },
//         fontStyle: 'fontStyle',
//         fontWeight: {
//           name: 'name',
//         },
//       },
//       height: 123,
//       horizontalTextAlignment: 'horizontalTextAlignment',
//       textWrap: 'textWrap',
//       verticalTextAlignment: 'verticalTextAlignment',
//       visibility: 'visibility',
//     },
//     placement: 'placement',
//     scrollStatus: 'scrollStatus',
//     totalAggregationOptions: [{
//       fieldId: 'fieldId',
//       totalAggregationFunction: {
//         simpleTotalAggregationFunction: 'simpleTotalAggregationFunction',
//       },
//     }],
//     totalCellStyle: {
//       backgroundColor: 'backgroundColor',
//       border: {
//         sideSpecificBorder: {
//           bottom: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//           innerHorizontal: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//           innerVertical: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//           left: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//           right: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//           top: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//         },
//         uniformBorder: {
//           color: 'color',
//           style: 'style',
//           thickness: 123,
//         },
//       },
//       fontConfiguration: {
//         fontColor: 'fontColor',
//         fontDecoration: 'fontDecoration',
//         fontFamily: 'fontFamily',
//         fontSize: {
//           absolute: 'absolute',
//           relative: 'relative',
//         },
//         fontStyle: 'fontStyle',
//         fontWeight: {
//           name: 'name',
//         },
//       },
//       height: 123,
//       horizontalTextAlignment: 'horizontalTextAlignment',
//       textWrap: 'textWrap',
//       verticalTextAlignment: 'verticalTextAlignment',
//       visibility: 'visibility',
//     },
//     totalsVisibility: 'totalsVisibility',
//     valueCellStyle: {
//       backgroundColor: 'backgroundColor',
//       border: {
//         sideSpecificBorder: {
//           bottom: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//           innerHorizontal: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//           innerVertical: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//           left: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//           right: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//           top: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//         },
//         uniformBorder: {
//           color: 'color',
//           style: 'style',
//           thickness: 123,
//         },
//       },
//       fontConfiguration: {
//         fontColor: 'fontColor',
//         fontDecoration: 'fontDecoration',
//         fontFamily: 'fontFamily',
//         fontSize: {
//           absolute: 'absolute',
//           relative: 'relative',
//         },
//         fontStyle: 'fontStyle',
//         fontWeight: {
//           name: 'name',
//         },
//       },
//       height: 123,
//       horizontalTextAlignment: 'horizontalTextAlignment',
//       textWrap: 'textWrap',
//       verticalTextAlignment: 'verticalTextAlignment',
//       visibility: 'visibility',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-pivottotaloptions.html
//
type CfnAnalysisPropsMixin_PivotTotalOptionsProperty struct {
	// The custom label string for the total cells.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-pivottotaloptions.html#cfn-quicksight-analysis-pivottotaloptions-customlabel
	//
	CustomLabel *string `field:"optional" json:"customLabel" yaml:"customLabel"`
	// The cell styling options for the total of header cells.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-pivottotaloptions.html#cfn-quicksight-analysis-pivottotaloptions-metricheadercellstyle
	//
	MetricHeaderCellStyle interface{} `field:"optional" json:"metricHeaderCellStyle" yaml:"metricHeaderCellStyle"`
	// The placement (start, end) for the total cells.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-pivottotaloptions.html#cfn-quicksight-analysis-pivottotaloptions-placement
	//
	Placement *string `field:"optional" json:"placement" yaml:"placement"`
	// The scroll status (pinned, scrolled) for the total cells.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-pivottotaloptions.html#cfn-quicksight-analysis-pivottotaloptions-scrollstatus
	//
	ScrollStatus *string `field:"optional" json:"scrollStatus" yaml:"scrollStatus"`
	// The total aggregation options for each value field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-pivottotaloptions.html#cfn-quicksight-analysis-pivottotaloptions-totalaggregationoptions
	//
	TotalAggregationOptions interface{} `field:"optional" json:"totalAggregationOptions" yaml:"totalAggregationOptions"`
	// The cell styling options for the total cells.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-pivottotaloptions.html#cfn-quicksight-analysis-pivottotaloptions-totalcellstyle
	//
	TotalCellStyle interface{} `field:"optional" json:"totalCellStyle" yaml:"totalCellStyle"`
	// The visibility configuration for the total cells.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-pivottotaloptions.html#cfn-quicksight-analysis-pivottotaloptions-totalsvisibility
	//
	TotalsVisibility *string `field:"optional" json:"totalsVisibility" yaml:"totalsVisibility"`
	// The cell styling options for the totals of value cells.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-pivottotaloptions.html#cfn-quicksight-analysis-pivottotaloptions-valuecellstyle
	//
	ValueCellStyle interface{} `field:"optional" json:"valueCellStyle" yaml:"valueCellStyle"`
}

