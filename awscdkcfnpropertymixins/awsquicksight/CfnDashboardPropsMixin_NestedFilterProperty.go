package awsquicksight


// A `NestedFilter` filters data with a subset of data that is defined by the nested inner filter.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const nestedFilterProperty: quicksight.CfnDashboardPropsMixin.NestedFilterProperty = {
//     column: {
//       columnName: 'columnName',
//       dataSetIdentifier: 'dataSetIdentifier',
//       topicIdentifier: 'topicIdentifier',
//     },
//     filterId: 'filterId',
//     includeInnerSet: false,
//     innerFilter: {
//       categoryInnerFilter: {
//         column: {
//           columnName: 'columnName',
//           dataSetIdentifier: 'dataSetIdentifier',
//           topicIdentifier: 'topicIdentifier',
//         },
//         configuration: {
//           customFilterConfiguration: {
//             categoryValue: 'categoryValue',
//             matchOperator: 'matchOperator',
//             nullOption: 'nullOption',
//             parameterName: 'parameterName',
//             selectAllOptions: 'selectAllOptions',
//           },
//           customFilterListConfiguration: {
//             categoryValues: ['categoryValues'],
//             matchOperator: 'matchOperator',
//             nullOption: 'nullOption',
//             selectAllOptions: 'selectAllOptions',
//           },
//           filterListConfiguration: {
//             categoryValues: ['categoryValues'],
//             matchOperator: 'matchOperator',
//             nullOption: 'nullOption',
//             selectAllOptions: 'selectAllOptions',
//           },
//         },
//         defaultFilterControlConfiguration: {
//           controlOptions: {
//             defaultDateTimePickerOptions: {
//               commitMode: 'commitMode',
//               displayOptions: {
//                 dateIconVisibility: 'dateIconVisibility',
//                 dateTimeFormat: 'dateTimeFormat',
//                 helperTextVisibility: 'helperTextVisibility',
//                 infoIconLabelOptions: {
//                   infoIconText: 'infoIconText',
//                   visibility: 'visibility',
//                 },
//                 titleOptions: {
//                   customLabel: 'customLabel',
//                   fontConfiguration: {
//                     fontColor: 'fontColor',
//                     fontDecoration: 'fontDecoration',
//                     fontFamily: 'fontFamily',
//                     fontSize: {
//                       absolute: 'absolute',
//                       relative: 'relative',
//                     },
//                     fontStyle: 'fontStyle',
//                     fontWeight: {
//                       name: 'name',
//                     },
//                   },
//                   visibility: 'visibility',
//                 },
//               },
//               type: 'type',
//             },
//             defaultDropdownOptions: {
//               commitMode: 'commitMode',
//               displayOptions: {
//                 infoIconLabelOptions: {
//                   infoIconText: 'infoIconText',
//                   visibility: 'visibility',
//                 },
//                 selectAllOptions: {
//                   visibility: 'visibility',
//                 },
//                 titleOptions: {
//                   customLabel: 'customLabel',
//                   fontConfiguration: {
//                     fontColor: 'fontColor',
//                     fontDecoration: 'fontDecoration',
//                     fontFamily: 'fontFamily',
//                     fontSize: {
//                       absolute: 'absolute',
//                       relative: 'relative',
//                     },
//                     fontStyle: 'fontStyle',
//                     fontWeight: {
//                       name: 'name',
//                     },
//                   },
//                   visibility: 'visibility',
//                 },
//               },
//               selectableValues: {
//                 values: ['values'],
//               },
//               type: 'type',
//             },
//             defaultListOptions: {
//               displayOptions: {
//                 infoIconLabelOptions: {
//                   infoIconText: 'infoIconText',
//                   visibility: 'visibility',
//                 },
//                 searchOptions: {
//                   visibility: 'visibility',
//                 },
//                 selectAllOptions: {
//                   visibility: 'visibility',
//                 },
//                 titleOptions: {
//                   customLabel: 'customLabel',
//                   fontConfiguration: {
//                     fontColor: 'fontColor',
//                     fontDecoration: 'fontDecoration',
//                     fontFamily: 'fontFamily',
//                     fontSize: {
//                       absolute: 'absolute',
//                       relative: 'relative',
//                     },
//                     fontStyle: 'fontStyle',
//                     fontWeight: {
//                       name: 'name',
//                     },
//                   },
//                   visibility: 'visibility',
//                 },
//               },
//               selectableValues: {
//                 values: ['values'],
//               },
//               type: 'type',
//             },
//             defaultRelativeDateTimeOptions: {
//               commitMode: 'commitMode',
//               displayOptions: {
//                 dateTimeFormat: 'dateTimeFormat',
//                 infoIconLabelOptions: {
//                   infoIconText: 'infoIconText',
//                   visibility: 'visibility',
//                 },
//                 titleOptions: {
//                   customLabel: 'customLabel',
//                   fontConfiguration: {
//                     fontColor: 'fontColor',
//                     fontDecoration: 'fontDecoration',
//                     fontFamily: 'fontFamily',
//                     fontSize: {
//                       absolute: 'absolute',
//                       relative: 'relative',
//                     },
//                     fontStyle: 'fontStyle',
//                     fontWeight: {
//                       name: 'name',
//                     },
//                   },
//                   visibility: 'visibility',
//                 },
//               },
//             },
//             defaultSliderOptions: {
//               displayOptions: {
//                 infoIconLabelOptions: {
//                   infoIconText: 'infoIconText',
//                   visibility: 'visibility',
//                 },
//                 titleOptions: {
//                   customLabel: 'customLabel',
//                   fontConfiguration: {
//                     fontColor: 'fontColor',
//                     fontDecoration: 'fontDecoration',
//                     fontFamily: 'fontFamily',
//                     fontSize: {
//                       absolute: 'absolute',
//                       relative: 'relative',
//                     },
//                     fontStyle: 'fontStyle',
//                     fontWeight: {
//                       name: 'name',
//                     },
//                   },
//                   visibility: 'visibility',
//                 },
//               },
//               maximumValue: 123,
//               minimumValue: 123,
//               stepSize: 123,
//               type: 'type',
//             },
//             defaultTextAreaOptions: {
//               delimiter: 'delimiter',
//               displayOptions: {
//                 infoIconLabelOptions: {
//                   infoIconText: 'infoIconText',
//                   visibility: 'visibility',
//                 },
//                 placeholderOptions: {
//                   visibility: 'visibility',
//                 },
//                 titleOptions: {
//                   customLabel: 'customLabel',
//                   fontConfiguration: {
//                     fontColor: 'fontColor',
//                     fontDecoration: 'fontDecoration',
//                     fontFamily: 'fontFamily',
//                     fontSize: {
//                       absolute: 'absolute',
//                       relative: 'relative',
//                     },
//                     fontStyle: 'fontStyle',
//                     fontWeight: {
//                       name: 'name',
//                     },
//                   },
//                   visibility: 'visibility',
//                 },
//               },
//             },
//             defaultTextFieldOptions: {
//               displayOptions: {
//                 infoIconLabelOptions: {
//                   infoIconText: 'infoIconText',
//                   visibility: 'visibility',
//                 },
//                 placeholderOptions: {
//                   visibility: 'visibility',
//                 },
//                 titleOptions: {
//                   customLabel: 'customLabel',
//                   fontConfiguration: {
//                     fontColor: 'fontColor',
//                     fontDecoration: 'fontDecoration',
//                     fontFamily: 'fontFamily',
//                     fontSize: {
//                       absolute: 'absolute',
//                       relative: 'relative',
//                     },
//                     fontStyle: 'fontStyle',
//                     fontWeight: {
//                       name: 'name',
//                     },
//                   },
//                   visibility: 'visibility',
//                 },
//               },
//             },
//           },
//           title: 'title',
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-nestedfilter.html
//
type CfnDashboardPropsMixin_NestedFilterProperty struct {
	// The column that the filter is applied to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-nestedfilter.html#cfn-quicksight-dashboard-nestedfilter-column
	//
	Column interface{} `field:"optional" json:"column" yaml:"column"`
	// An identifier that uniquely identifies a filter within a dashboard, analysis, or template.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-nestedfilter.html#cfn-quicksight-dashboard-nestedfilter-filterid
	//
	FilterId *string `field:"optional" json:"filterId" yaml:"filterId"`
	// A boolean condition to include or exclude the subset that is defined by the values of the nested inner filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-nestedfilter.html#cfn-quicksight-dashboard-nestedfilter-includeinnerset
	//
	// Default: - false.
	//
	IncludeInnerSet interface{} `field:"optional" json:"includeInnerSet" yaml:"includeInnerSet"`
	// The `InnerFilter` defines the subset of data to be used with the `NestedFilter` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-nestedfilter.html#cfn-quicksight-dashboard-nestedfilter-innerfilter
	//
	InnerFilter interface{} `field:"optional" json:"innerFilter" yaml:"innerFilter"`
}

