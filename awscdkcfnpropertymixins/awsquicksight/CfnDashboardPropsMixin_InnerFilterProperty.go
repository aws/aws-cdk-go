package awsquicksight


// The `InnerFilter` defines the subset of data to be used with the `NestedFilter` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const innerFilterProperty: quicksight.CfnDashboardPropsMixin.InnerFilterProperty = {
//     categoryInnerFilter: {
//       column: {
//         columnName: 'columnName',
//         dataSetIdentifier: 'dataSetIdentifier',
//         topicIdentifier: 'topicIdentifier',
//       },
//       configuration: {
//         customFilterConfiguration: {
//           categoryValue: 'categoryValue',
//           matchOperator: 'matchOperator',
//           nullOption: 'nullOption',
//           parameterName: 'parameterName',
//           selectAllOptions: 'selectAllOptions',
//         },
//         customFilterListConfiguration: {
//           categoryValues: ['categoryValues'],
//           matchOperator: 'matchOperator',
//           nullOption: 'nullOption',
//           selectAllOptions: 'selectAllOptions',
//         },
//         filterListConfiguration: {
//           categoryValues: ['categoryValues'],
//           matchOperator: 'matchOperator',
//           nullOption: 'nullOption',
//           selectAllOptions: 'selectAllOptions',
//         },
//       },
//       defaultFilterControlConfiguration: {
//         controlOptions: {
//           defaultDateTimePickerOptions: {
//             commitMode: 'commitMode',
//             displayOptions: {
//               dateIconVisibility: 'dateIconVisibility',
//               dateTimeFormat: 'dateTimeFormat',
//               helperTextVisibility: 'helperTextVisibility',
//               infoIconLabelOptions: {
//                 infoIconText: 'infoIconText',
//                 visibility: 'visibility',
//               },
//               titleOptions: {
//                 customLabel: 'customLabel',
//                 fontConfiguration: {
//                   fontColor: 'fontColor',
//                   fontDecoration: 'fontDecoration',
//                   fontFamily: 'fontFamily',
//                   fontSize: {
//                     absolute: 'absolute',
//                     relative: 'relative',
//                   },
//                   fontStyle: 'fontStyle',
//                   fontWeight: {
//                     name: 'name',
//                   },
//                 },
//                 visibility: 'visibility',
//               },
//             },
//             type: 'type',
//           },
//           defaultDropdownOptions: {
//             commitMode: 'commitMode',
//             displayOptions: {
//               infoIconLabelOptions: {
//                 infoIconText: 'infoIconText',
//                 visibility: 'visibility',
//               },
//               selectAllOptions: {
//                 visibility: 'visibility',
//               },
//               titleOptions: {
//                 customLabel: 'customLabel',
//                 fontConfiguration: {
//                   fontColor: 'fontColor',
//                   fontDecoration: 'fontDecoration',
//                   fontFamily: 'fontFamily',
//                   fontSize: {
//                     absolute: 'absolute',
//                     relative: 'relative',
//                   },
//                   fontStyle: 'fontStyle',
//                   fontWeight: {
//                     name: 'name',
//                   },
//                 },
//                 visibility: 'visibility',
//               },
//             },
//             selectableValues: {
//               values: ['values'],
//             },
//             type: 'type',
//           },
//           defaultListOptions: {
//             displayOptions: {
//               infoIconLabelOptions: {
//                 infoIconText: 'infoIconText',
//                 visibility: 'visibility',
//               },
//               searchOptions: {
//                 visibility: 'visibility',
//               },
//               selectAllOptions: {
//                 visibility: 'visibility',
//               },
//               titleOptions: {
//                 customLabel: 'customLabel',
//                 fontConfiguration: {
//                   fontColor: 'fontColor',
//                   fontDecoration: 'fontDecoration',
//                   fontFamily: 'fontFamily',
//                   fontSize: {
//                     absolute: 'absolute',
//                     relative: 'relative',
//                   },
//                   fontStyle: 'fontStyle',
//                   fontWeight: {
//                     name: 'name',
//                   },
//                 },
//                 visibility: 'visibility',
//               },
//             },
//             selectableValues: {
//               values: ['values'],
//             },
//             type: 'type',
//           },
//           defaultRelativeDateTimeOptions: {
//             commitMode: 'commitMode',
//             displayOptions: {
//               dateTimeFormat: 'dateTimeFormat',
//               infoIconLabelOptions: {
//                 infoIconText: 'infoIconText',
//                 visibility: 'visibility',
//               },
//               titleOptions: {
//                 customLabel: 'customLabel',
//                 fontConfiguration: {
//                   fontColor: 'fontColor',
//                   fontDecoration: 'fontDecoration',
//                   fontFamily: 'fontFamily',
//                   fontSize: {
//                     absolute: 'absolute',
//                     relative: 'relative',
//                   },
//                   fontStyle: 'fontStyle',
//                   fontWeight: {
//                     name: 'name',
//                   },
//                 },
//                 visibility: 'visibility',
//               },
//             },
//           },
//           defaultSliderOptions: {
//             displayOptions: {
//               infoIconLabelOptions: {
//                 infoIconText: 'infoIconText',
//                 visibility: 'visibility',
//               },
//               titleOptions: {
//                 customLabel: 'customLabel',
//                 fontConfiguration: {
//                   fontColor: 'fontColor',
//                   fontDecoration: 'fontDecoration',
//                   fontFamily: 'fontFamily',
//                   fontSize: {
//                     absolute: 'absolute',
//                     relative: 'relative',
//                   },
//                   fontStyle: 'fontStyle',
//                   fontWeight: {
//                     name: 'name',
//                   },
//                 },
//                 visibility: 'visibility',
//               },
//             },
//             maximumValue: 123,
//             minimumValue: 123,
//             stepSize: 123,
//             type: 'type',
//           },
//           defaultTextAreaOptions: {
//             delimiter: 'delimiter',
//             displayOptions: {
//               infoIconLabelOptions: {
//                 infoIconText: 'infoIconText',
//                 visibility: 'visibility',
//               },
//               placeholderOptions: {
//                 visibility: 'visibility',
//               },
//               titleOptions: {
//                 customLabel: 'customLabel',
//                 fontConfiguration: {
//                   fontColor: 'fontColor',
//                   fontDecoration: 'fontDecoration',
//                   fontFamily: 'fontFamily',
//                   fontSize: {
//                     absolute: 'absolute',
//                     relative: 'relative',
//                   },
//                   fontStyle: 'fontStyle',
//                   fontWeight: {
//                     name: 'name',
//                   },
//                 },
//                 visibility: 'visibility',
//               },
//             },
//           },
//           defaultTextFieldOptions: {
//             displayOptions: {
//               infoIconLabelOptions: {
//                 infoIconText: 'infoIconText',
//                 visibility: 'visibility',
//               },
//               placeholderOptions: {
//                 visibility: 'visibility',
//               },
//               titleOptions: {
//                 customLabel: 'customLabel',
//                 fontConfiguration: {
//                   fontColor: 'fontColor',
//                   fontDecoration: 'fontDecoration',
//                   fontFamily: 'fontFamily',
//                   fontSize: {
//                     absolute: 'absolute',
//                     relative: 'relative',
//                   },
//                   fontStyle: 'fontStyle',
//                   fontWeight: {
//                     name: 'name',
//                   },
//                 },
//                 visibility: 'visibility',
//               },
//             },
//           },
//         },
//         title: 'title',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-innerfilter.html
//
type CfnDashboardPropsMixin_InnerFilterProperty struct {
	// A `CategoryInnerFilter` filters text values for the `NestedFilter` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-innerfilter.html#cfn-quicksight-dashboard-innerfilter-categoryinnerfilter
	//
	CategoryInnerFilter interface{} `field:"optional" json:"categoryInnerFilter" yaml:"categoryInnerFilter"`
}

