package awsquicksight


// A `RelativeDatesFilter` filters relative dates values.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const relativeDatesFilterProperty: quicksight.CfnDashboardPropsMixin.RelativeDatesFilterProperty = {
//     anchorDateConfiguration: {
//       anchorOption: 'anchorOption',
//       parameterName: 'parameterName',
//     },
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
//     minimumGranularity: 'minimumGranularity',
//     nullOption: 'nullOption',
//     parameterName: 'parameterName',
//     relativeDateType: 'relativeDateType',
//     relativeDateValue: 123,
//     timeGranularity: 'timeGranularity',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-relativedatesfilter.html
//
type CfnDashboardPropsMixin_RelativeDatesFilterProperty struct {
	// The date configuration of the filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-relativedatesfilter.html#cfn-quicksight-dashboard-relativedatesfilter-anchordateconfiguration
	//
	AnchorDateConfiguration interface{} `field:"optional" json:"anchorDateConfiguration" yaml:"anchorDateConfiguration"`
	// The column that the filter is applied to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-relativedatesfilter.html#cfn-quicksight-dashboard-relativedatesfilter-column
	//
	Column interface{} `field:"optional" json:"column" yaml:"column"`
	// The default configurations for the associated controls.
	//
	// This applies only for filters that are scoped to multiple sheets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-relativedatesfilter.html#cfn-quicksight-dashboard-relativedatesfilter-defaultfiltercontrolconfiguration
	//
	DefaultFilterControlConfiguration interface{} `field:"optional" json:"defaultFilterControlConfiguration" yaml:"defaultFilterControlConfiguration"`
	// The configuration for the exclude period of the filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-relativedatesfilter.html#cfn-quicksight-dashboard-relativedatesfilter-excludeperiodconfiguration
	//
	ExcludePeriodConfiguration interface{} `field:"optional" json:"excludePeriodConfiguration" yaml:"excludePeriodConfiguration"`
	// An identifier that uniquely identifies a filter within a dashboard, analysis, or template.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-relativedatesfilter.html#cfn-quicksight-dashboard-relativedatesfilter-filterid
	//
	FilterId *string `field:"optional" json:"filterId" yaml:"filterId"`
	// The minimum granularity (period granularity) of the relative dates filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-relativedatesfilter.html#cfn-quicksight-dashboard-relativedatesfilter-minimumgranularity
	//
	MinimumGranularity *string `field:"optional" json:"minimumGranularity" yaml:"minimumGranularity"`
	// This option determines how null values should be treated when filtering data.
	//
	// - `ALL_VALUES` : Include null values in filtered results.
	// - `NULLS_ONLY` : Only include null values in filtered results.
	// - `NON_NULLS_ONLY` : Exclude null values from filtered results.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-relativedatesfilter.html#cfn-quicksight-dashboard-relativedatesfilter-nulloption
	//
	NullOption *string `field:"optional" json:"nullOption" yaml:"nullOption"`
	// The parameter whose value should be used for the filter value.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-relativedatesfilter.html#cfn-quicksight-dashboard-relativedatesfilter-parametername
	//
	ParameterName *string `field:"optional" json:"parameterName" yaml:"parameterName"`
	// The range date type of the filter. Choose one of the options below:.
	//
	// - `PREVIOUS`
	// - `THIS`
	// - `LAST`
	// - `NOW`
	// - `NEXT`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-relativedatesfilter.html#cfn-quicksight-dashboard-relativedatesfilter-relativedatetype
	//
	RelativeDateType *string `field:"optional" json:"relativeDateType" yaml:"relativeDateType"`
	// The date value of the filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-relativedatesfilter.html#cfn-quicksight-dashboard-relativedatesfilter-relativedatevalue
	//
	RelativeDateValue *float64 `field:"optional" json:"relativeDateValue" yaml:"relativeDateValue"`
	// The level of time precision that is used to aggregate `DateTime` values.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-relativedatesfilter.html#cfn-quicksight-dashboard-relativedatesfilter-timegranularity
	//
	TimeGranularity *string `field:"optional" json:"timeGranularity" yaml:"timeGranularity"`
}

