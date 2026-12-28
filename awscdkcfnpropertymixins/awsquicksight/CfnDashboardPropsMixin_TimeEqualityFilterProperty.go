package awsquicksight


// A `TimeEqualityFilter` filters values that are equal to a given value.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const timeEqualityFilterProperty: quicksight.CfnDashboardPropsMixin.TimeEqualityFilterProperty = {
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
//     filterId: 'filterId',
//     parameterName: 'parameterName',
//     rollingDate: {
//       dataSetIdentifier: 'dataSetIdentifier',
//       expression: 'expression',
//     },
//     timeGranularity: 'timeGranularity',
//     value: 'value',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-timeequalityfilter.html
//
type CfnDashboardPropsMixin_TimeEqualityFilterProperty struct {
	// The column that the filter is applied to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-timeequalityfilter.html#cfn-quicksight-dashboard-timeequalityfilter-column
	//
	Column interface{} `field:"optional" json:"column" yaml:"column"`
	// The default configurations for the associated controls.
	//
	// This applies only for filters that are scoped to multiple sheets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-timeequalityfilter.html#cfn-quicksight-dashboard-timeequalityfilter-defaultfiltercontrolconfiguration
	//
	DefaultFilterControlConfiguration interface{} `field:"optional" json:"defaultFilterControlConfiguration" yaml:"defaultFilterControlConfiguration"`
	// An identifier that uniquely identifies a filter within a dashboard, analysis, or template.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-timeequalityfilter.html#cfn-quicksight-dashboard-timeequalityfilter-filterid
	//
	FilterId *string `field:"optional" json:"filterId" yaml:"filterId"`
	// The parameter whose value should be used for the filter value.
	//
	// This field is mutually exclusive to `Value` and `RollingDate` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-timeequalityfilter.html#cfn-quicksight-dashboard-timeequalityfilter-parametername
	//
	ParameterName *string `field:"optional" json:"parameterName" yaml:"parameterName"`
	// The rolling date input for the `TimeEquality` filter.
	//
	// This field is mutually exclusive to `Value` and `ParameterName` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-timeequalityfilter.html#cfn-quicksight-dashboard-timeequalityfilter-rollingdate
	//
	RollingDate interface{} `field:"optional" json:"rollingDate" yaml:"rollingDate"`
	// The level of time precision that is used to aggregate `DateTime` values.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-timeequalityfilter.html#cfn-quicksight-dashboard-timeequalityfilter-timegranularity
	//
	TimeGranularity *string `field:"optional" json:"timeGranularity" yaml:"timeGranularity"`
	// The value of a `TimeEquality` filter.
	//
	// This field is mutually exclusive to `RollingDate` and `ParameterName` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-timeequalityfilter.html#cfn-quicksight-dashboard-timeequalityfilter-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

