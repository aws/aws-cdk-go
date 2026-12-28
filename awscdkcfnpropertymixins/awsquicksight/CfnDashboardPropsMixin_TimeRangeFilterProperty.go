package awsquicksight


// A `TimeRangeFilter` filters values that are between two specified values.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const timeRangeFilterProperty: quicksight.CfnDashboardPropsMixin.TimeRangeFilterProperty = {
//     column: {
//       columnName: 'columnName',
//       dataSetIdentifier: 'dataSetIdentifier',
//       topicIdentifier: 'topicIdentifier',
//     },
//     defaultFilterControlConfiguration: {
//       controlOptions: {
//         defaultDateTimePickerOptions: {
//           commitMode: 'commitMode',
//           displayOptions: {
//             dateIconVisibility: 'dateIconVisibility',
//             dateTimeFormat: 'dateTimeFormat',
//             helperTextVisibility: 'helperTextVisibility',
//             infoIconLabelOptions: {
//               infoIconText: 'infoIconText',
//               visibility: 'visibility',
//             },
//             titleOptions: {
//               customLabel: 'customLabel',
//               fontConfiguration: {
//                 fontColor: 'fontColor',
//                 fontDecoration: 'fontDecoration',
//                 fontFamily: 'fontFamily',
//                 fontSize: {
//                   absolute: 'absolute',
//                   relative: 'relative',
//                 },
//                 fontStyle: 'fontStyle',
//                 fontWeight: {
//                   name: 'name',
//                 },
//               },
//               visibility: 'visibility',
//             },
//           },
//           type: 'type',
//         },
//         defaultDropdownOptions: {
//           commitMode: 'commitMode',
//           displayOptions: {
//             infoIconLabelOptions: {
//               infoIconText: 'infoIconText',
//               visibility: 'visibility',
//             },
//             selectAllOptions: {
//               visibility: 'visibility',
//             },
//             titleOptions: {
//               customLabel: 'customLabel',
//               fontConfiguration: {
//                 fontColor: 'fontColor',
//                 fontDecoration: 'fontDecoration',
//                 fontFamily: 'fontFamily',
//                 fontSize: {
//                   absolute: 'absolute',
//                   relative: 'relative',
//                 },
//                 fontStyle: 'fontStyle',
//                 fontWeight: {
//                   name: 'name',
//                 },
//               },
//               visibility: 'visibility',
//             },
//           },
//           selectableValues: {
//             values: ['values'],
//           },
//           type: 'type',
//         },
//         defaultListOptions: {
//           displayOptions: {
//             infoIconLabelOptions: {
//               infoIconText: 'infoIconText',
//               visibility: 'visibility',
//             },
//             searchOptions: {
//               visibility: 'visibility',
//             },
//             selectAllOptions: {
//               visibility: 'visibility',
//             },
//             titleOptions: {
//               customLabel: 'customLabel',
//               fontConfiguration: {
//                 fontColor: 'fontColor',
//                 fontDecoration: 'fontDecoration',
//                 fontFamily: 'fontFamily',
//                 fontSize: {
//                   absolute: 'absolute',
//                   relative: 'relative',
//                 },
//                 fontStyle: 'fontStyle',
//                 fontWeight: {
//                   name: 'name',
//                 },
//               },
//               visibility: 'visibility',
//             },
//           },
//           selectableValues: {
//             values: ['values'],
//           },
//           type: 'type',
//         },
//         defaultRelativeDateTimeOptions: {
//           commitMode: 'commitMode',
//           displayOptions: {
//             dateTimeFormat: 'dateTimeFormat',
//             infoIconLabelOptions: {
//               infoIconText: 'infoIconText',
//               visibility: 'visibility',
//             },
//             titleOptions: {
//               customLabel: 'customLabel',
//               fontConfiguration: {
//                 fontColor: 'fontColor',
//                 fontDecoration: 'fontDecoration',
//                 fontFamily: 'fontFamily',
//                 fontSize: {
//                   absolute: 'absolute',
//                   relative: 'relative',
//                 },
//                 fontStyle: 'fontStyle',
//                 fontWeight: {
//                   name: 'name',
//                 },
//               },
//               visibility: 'visibility',
//             },
//           },
//         },
//         defaultSliderOptions: {
//           displayOptions: {
//             infoIconLabelOptions: {
//               infoIconText: 'infoIconText',
//               visibility: 'visibility',
//             },
//             titleOptions: {
//               customLabel: 'customLabel',
//               fontConfiguration: {
//                 fontColor: 'fontColor',
//                 fontDecoration: 'fontDecoration',
//                 fontFamily: 'fontFamily',
//                 fontSize: {
//                   absolute: 'absolute',
//                   relative: 'relative',
//                 },
//                 fontStyle: 'fontStyle',
//                 fontWeight: {
//                   name: 'name',
//                 },
//               },
//               visibility: 'visibility',
//             },
//           },
//           maximumValue: 123,
//           minimumValue: 123,
//           stepSize: 123,
//           type: 'type',
//         },
//         defaultTextAreaOptions: {
//           delimiter: 'delimiter',
//           displayOptions: {
//             infoIconLabelOptions: {
//               infoIconText: 'infoIconText',
//               visibility: 'visibility',
//             },
//             placeholderOptions: {
//               visibility: 'visibility',
//             },
//             titleOptions: {
//               customLabel: 'customLabel',
//               fontConfiguration: {
//                 fontColor: 'fontColor',
//                 fontDecoration: 'fontDecoration',
//                 fontFamily: 'fontFamily',
//                 fontSize: {
//                   absolute: 'absolute',
//                   relative: 'relative',
//                 },
//                 fontStyle: 'fontStyle',
//                 fontWeight: {
//                   name: 'name',
//                 },
//               },
//               visibility: 'visibility',
//             },
//           },
//         },
//         defaultTextFieldOptions: {
//           displayOptions: {
//             infoIconLabelOptions: {
//               infoIconText: 'infoIconText',
//               visibility: 'visibility',
//             },
//             placeholderOptions: {
//               visibility: 'visibility',
//             },
//             titleOptions: {
//               customLabel: 'customLabel',
//               fontConfiguration: {
//                 fontColor: 'fontColor',
//                 fontDecoration: 'fontDecoration',
//                 fontFamily: 'fontFamily',
//                 fontSize: {
//                   absolute: 'absolute',
//                   relative: 'relative',
//                 },
//                 fontStyle: 'fontStyle',
//                 fontWeight: {
//                   name: 'name',
//                 },
//               },
//               visibility: 'visibility',
//             },
//           },
//         },
//       },
//       title: 'title',
//     },
//     excludePeriodConfiguration: {
//       amount: 123,
//       granularity: 'granularity',
//       status: 'status',
//     },
//     filterId: 'filterId',
//     includeMaximum: false,
//     includeMinimum: false,
//     nullOption: 'nullOption',
//     rangeMaximumValue: {
//       parameter: 'parameter',
//       rollingDate: {
//         dataSetIdentifier: 'dataSetIdentifier',
//         expression: 'expression',
//       },
//       staticValue: 'staticValue',
//     },
//     rangeMinimumValue: {
//       parameter: 'parameter',
//       rollingDate: {
//         dataSetIdentifier: 'dataSetIdentifier',
//         expression: 'expression',
//       },
//       staticValue: 'staticValue',
//     },
//     timeGranularity: 'timeGranularity',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-timerangefilter.html
//
type CfnDashboardPropsMixin_TimeRangeFilterProperty struct {
	// The column that the filter is applied to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-timerangefilter.html#cfn-quicksight-dashboard-timerangefilter-column
	//
	Column interface{} `field:"optional" json:"column" yaml:"column"`
	// The default configurations for the associated controls.
	//
	// This applies only for filters that are scoped to multiple sheets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-timerangefilter.html#cfn-quicksight-dashboard-timerangefilter-defaultfiltercontrolconfiguration
	//
	DefaultFilterControlConfiguration interface{} `field:"optional" json:"defaultFilterControlConfiguration" yaml:"defaultFilterControlConfiguration"`
	// The exclude period of the time range filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-timerangefilter.html#cfn-quicksight-dashboard-timerangefilter-excludeperiodconfiguration
	//
	ExcludePeriodConfiguration interface{} `field:"optional" json:"excludePeriodConfiguration" yaml:"excludePeriodConfiguration"`
	// An identifier that uniquely identifies a filter within a dashboard, analysis, or template.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-timerangefilter.html#cfn-quicksight-dashboard-timerangefilter-filterid
	//
	FilterId *string `field:"optional" json:"filterId" yaml:"filterId"`
	// Determines whether the maximum value in the filter value range should be included in the filtered results.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-timerangefilter.html#cfn-quicksight-dashboard-timerangefilter-includemaximum
	//
	IncludeMaximum interface{} `field:"optional" json:"includeMaximum" yaml:"includeMaximum"`
	// Determines whether the minimum value in the filter value range should be included in the filtered results.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-timerangefilter.html#cfn-quicksight-dashboard-timerangefilter-includeminimum
	//
	IncludeMinimum interface{} `field:"optional" json:"includeMinimum" yaml:"includeMinimum"`
	// This option determines how null values should be treated when filtering data.
	//
	// - `ALL_VALUES` : Include null values in filtered results.
	// - `NULLS_ONLY` : Only include null values in filtered results.
	// - `NON_NULLS_ONLY` : Exclude null values from filtered results.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-timerangefilter.html#cfn-quicksight-dashboard-timerangefilter-nulloption
	//
	NullOption *string `field:"optional" json:"nullOption" yaml:"nullOption"`
	// The maximum value for the filter value range.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-timerangefilter.html#cfn-quicksight-dashboard-timerangefilter-rangemaximumvalue
	//
	RangeMaximumValue interface{} `field:"optional" json:"rangeMaximumValue" yaml:"rangeMaximumValue"`
	// The minimum value for the filter value range.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-timerangefilter.html#cfn-quicksight-dashboard-timerangefilter-rangeminimumvalue
	//
	RangeMinimumValue interface{} `field:"optional" json:"rangeMinimumValue" yaml:"rangeMinimumValue"`
	// The level of time precision that is used to aggregate `DateTime` values.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-timerangefilter.html#cfn-quicksight-dashboard-timerangefilter-timegranularity
	//
	TimeGranularity *string `field:"optional" json:"timeGranularity" yaml:"timeGranularity"`
}

