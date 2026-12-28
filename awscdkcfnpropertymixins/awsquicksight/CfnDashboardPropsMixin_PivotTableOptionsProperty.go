package awsquicksight


// The table options for a pivot table visual.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const pivotTableOptionsProperty: quicksight.CfnDashboardPropsMixin.PivotTableOptionsProperty = {
//     cellStyle: {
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
//     collapsedRowDimensionsVisibility: 'collapsedRowDimensionsVisibility',
//     columnHeaderStyle: {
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
//     columnNamesVisibility: 'columnNamesVisibility',
//     defaultCellWidth: 'defaultCellWidth',
//     metricPlacement: 'metricPlacement',
//     rowAlternateColorOptions: {
//       rowAlternateColors: ['rowAlternateColors'],
//       status: 'status',
//       usePrimaryBackgroundColor: 'usePrimaryBackgroundColor',
//     },
//     rowFieldNamesStyle: {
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
//     rowHeaderStyle: {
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
//     rowsLabelOptions: {
//       customLabel: 'customLabel',
//       visibility: 'visibility',
//     },
//     rowsLayout: 'rowsLayout',
//     singleMetricVisibility: 'singleMetricVisibility',
//     toggleButtonsVisibility: 'toggleButtonsVisibility',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottableoptions.html
//
type CfnDashboardPropsMixin_PivotTableOptionsProperty struct {
	// The table cell style of cells.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottableoptions.html#cfn-quicksight-dashboard-pivottableoptions-cellstyle
	//
	CellStyle interface{} `field:"optional" json:"cellStyle" yaml:"cellStyle"`
	// The visibility setting of a pivot table's collapsed row dimension fields.
	//
	// If the value of this structure is `HIDDEN` , all collapsed columns in a pivot table are automatically hidden. The default value is `VISIBLE` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottableoptions.html#cfn-quicksight-dashboard-pivottableoptions-collapsedrowdimensionsvisibility
	//
	CollapsedRowDimensionsVisibility *string `field:"optional" json:"collapsedRowDimensionsVisibility" yaml:"collapsedRowDimensionsVisibility"`
	// The table cell style of the column header.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottableoptions.html#cfn-quicksight-dashboard-pivottableoptions-columnheaderstyle
	//
	ColumnHeaderStyle interface{} `field:"optional" json:"columnHeaderStyle" yaml:"columnHeaderStyle"`
	// The visibility of the column names.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottableoptions.html#cfn-quicksight-dashboard-pivottableoptions-columnnamesvisibility
	//
	ColumnNamesVisibility *string `field:"optional" json:"columnNamesVisibility" yaml:"columnNamesVisibility"`
	// The default cell width of the pivot table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottableoptions.html#cfn-quicksight-dashboard-pivottableoptions-defaultcellwidth
	//
	DefaultCellWidth *string `field:"optional" json:"defaultCellWidth" yaml:"defaultCellWidth"`
	// The metric placement (row, column) options.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottableoptions.html#cfn-quicksight-dashboard-pivottableoptions-metricplacement
	//
	MetricPlacement *string `field:"optional" json:"metricPlacement" yaml:"metricPlacement"`
	// The row alternate color options (widget status, row alternate colors).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottableoptions.html#cfn-quicksight-dashboard-pivottableoptions-rowalternatecoloroptions
	//
	RowAlternateColorOptions interface{} `field:"optional" json:"rowAlternateColorOptions" yaml:"rowAlternateColorOptions"`
	// The table cell style of row field names.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottableoptions.html#cfn-quicksight-dashboard-pivottableoptions-rowfieldnamesstyle
	//
	RowFieldNamesStyle interface{} `field:"optional" json:"rowFieldNamesStyle" yaml:"rowFieldNamesStyle"`
	// The table cell style of the row headers.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottableoptions.html#cfn-quicksight-dashboard-pivottableoptions-rowheaderstyle
	//
	RowHeaderStyle interface{} `field:"optional" json:"rowHeaderStyle" yaml:"rowHeaderStyle"`
	// The options for the label that is located above the row headers.
	//
	// This option is only applicable when `RowsLayout` is set to `HIERARCHY` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottableoptions.html#cfn-quicksight-dashboard-pivottableoptions-rowslabeloptions
	//
	RowsLabelOptions interface{} `field:"optional" json:"rowsLabelOptions" yaml:"rowsLabelOptions"`
	// The layout for the row dimension headers of a pivot table. Choose one of the following options.
	//
	// - `TABULAR` : (Default) Each row field is displayed in a separate column.
	// - `HIERARCHY` : All row fields are displayed in a single column. Indentation is used to differentiate row headers of different fields.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottableoptions.html#cfn-quicksight-dashboard-pivottableoptions-rowslayout
	//
	RowsLayout *string `field:"optional" json:"rowsLayout" yaml:"rowsLayout"`
	// The visibility of the single metric options.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottableoptions.html#cfn-quicksight-dashboard-pivottableoptions-singlemetricvisibility
	//
	SingleMetricVisibility *string `field:"optional" json:"singleMetricVisibility" yaml:"singleMetricVisibility"`
	// Determines the visibility of the pivot table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottableoptions.html#cfn-quicksight-dashboard-pivottableoptions-togglebuttonsvisibility
	//
	ToggleButtonsVisibility *string `field:"optional" json:"toggleButtonsVisibility" yaml:"toggleButtonsVisibility"`
}

