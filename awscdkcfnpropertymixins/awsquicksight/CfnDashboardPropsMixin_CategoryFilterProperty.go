package awsquicksight


// A `CategoryFilter` filters text values.
//
// For more information, see [Adding text filters](https://docs.aws.amazon.com/quicksight/latest/user/add-a-text-filter-data-prep.html) in the *Amazon Quick Suite User Guide* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const categoryFilterProperty: quicksight.CfnDashboardPropsMixin.CategoryFilterProperty = {
//     column: {
//       columnName: 'columnName',
//       dataSetIdentifier: 'dataSetIdentifier',
//       topicIdentifier: 'topicIdentifier',
//     },
//     configuration: {
//       customFilterConfiguration: {
//         categoryValue: 'categoryValue',
//         matchOperator: 'matchOperator',
//         nullOption: 'nullOption',
//         parameterName: 'parameterName',
//         selectAllOptions: 'selectAllOptions',
//       },
//       customFilterListConfiguration: {
//         categoryValues: ['categoryValues'],
//         matchOperator: 'matchOperator',
//         nullOption: 'nullOption',
//         selectAllOptions: 'selectAllOptions',
//       },
//       filterListConfiguration: {
//         categoryValues: ['categoryValues'],
//         matchOperator: 'matchOperator',
//         nullOption: 'nullOption',
//         selectAllOptions: 'selectAllOptions',
//       },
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
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-categoryfilter.html
//
type CfnDashboardPropsMixin_CategoryFilterProperty struct {
	// The column that the filter is applied to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-categoryfilter.html#cfn-quicksight-dashboard-categoryfilter-column
	//
	Column interface{} `field:"optional" json:"column" yaml:"column"`
	// The configuration for a `CategoryFilter` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-categoryfilter.html#cfn-quicksight-dashboard-categoryfilter-configuration
	//
	Configuration interface{} `field:"optional" json:"configuration" yaml:"configuration"`
	// The default configurations for the associated controls.
	//
	// This applies only for filters that are scoped to multiple sheets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-categoryfilter.html#cfn-quicksight-dashboard-categoryfilter-defaultfiltercontrolconfiguration
	//
	DefaultFilterControlConfiguration interface{} `field:"optional" json:"defaultFilterControlConfiguration" yaml:"defaultFilterControlConfiguration"`
	// An identifier that uniquely identifies a filter within a dashboard, analysis, or template.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-categoryfilter.html#cfn-quicksight-dashboard-categoryfilter-filterid
	//
	FilterId *string `field:"optional" json:"filterId" yaml:"filterId"`
}

