package awsquicksight


// The control of a filter that is used to interact with a dashboard or an analysis.
//
// This is a union type structure. For this structure to be valid, only one of the attributes can be defined.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const filterControlProperty: quicksight.CfnDashboardPropsMixin.FilterControlProperty = {
//     crossSheet: {
//       cascadingControlConfiguration: {
//         sourceControls: [{
//           columnToMatch: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           sourceSheetControlId: 'sourceSheetControlId',
//         }],
//       },
//       filterControlId: 'filterControlId',
//       sourceFilterId: 'sourceFilterId',
//     },
//     dateTimePicker: {
//       commitMode: 'commitMode',
//       displayOptions: {
//         dateIconVisibility: 'dateIconVisibility',
//         dateTimeFormat: 'dateTimeFormat',
//         helperTextVisibility: 'helperTextVisibility',
//         infoIconLabelOptions: {
//           infoIconText: 'infoIconText',
//           visibility: 'visibility',
//         },
//         titleOptions: {
//           customLabel: 'customLabel',
//           fontConfiguration: {
//             fontColor: 'fontColor',
//             fontDecoration: 'fontDecoration',
//             fontFamily: 'fontFamily',
//             fontSize: {
//               absolute: 'absolute',
//               relative: 'relative',
//             },
//             fontStyle: 'fontStyle',
//             fontWeight: {
//               name: 'name',
//             },
//           },
//           visibility: 'visibility',
//         },
//       },
//       filterControlId: 'filterControlId',
//       sourceFilterId: 'sourceFilterId',
//       title: 'title',
//       type: 'type',
//     },
//     dropdown: {
//       cascadingControlConfiguration: {
//         sourceControls: [{
//           columnToMatch: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           sourceSheetControlId: 'sourceSheetControlId',
//         }],
//       },
//       commitMode: 'commitMode',
//       displayOptions: {
//         infoIconLabelOptions: {
//           infoIconText: 'infoIconText',
//           visibility: 'visibility',
//         },
//         selectAllOptions: {
//           visibility: 'visibility',
//         },
//         titleOptions: {
//           customLabel: 'customLabel',
//           fontConfiguration: {
//             fontColor: 'fontColor',
//             fontDecoration: 'fontDecoration',
//             fontFamily: 'fontFamily',
//             fontSize: {
//               absolute: 'absolute',
//               relative: 'relative',
//             },
//             fontStyle: 'fontStyle',
//             fontWeight: {
//               name: 'name',
//             },
//           },
//           visibility: 'visibility',
//         },
//       },
//       filterControlId: 'filterControlId',
//       selectableValues: {
//         values: ['values'],
//       },
//       sourceFilterId: 'sourceFilterId',
//       title: 'title',
//       type: 'type',
//     },
//     list: {
//       cascadingControlConfiguration: {
//         sourceControls: [{
//           columnToMatch: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           sourceSheetControlId: 'sourceSheetControlId',
//         }],
//       },
//       displayOptions: {
//         infoIconLabelOptions: {
//           infoIconText: 'infoIconText',
//           visibility: 'visibility',
//         },
//         searchOptions: {
//           visibility: 'visibility',
//         },
//         selectAllOptions: {
//           visibility: 'visibility',
//         },
//         titleOptions: {
//           customLabel: 'customLabel',
//           fontConfiguration: {
//             fontColor: 'fontColor',
//             fontDecoration: 'fontDecoration',
//             fontFamily: 'fontFamily',
//             fontSize: {
//               absolute: 'absolute',
//               relative: 'relative',
//             },
//             fontStyle: 'fontStyle',
//             fontWeight: {
//               name: 'name',
//             },
//           },
//           visibility: 'visibility',
//         },
//       },
//       filterControlId: 'filterControlId',
//       selectableValues: {
//         values: ['values'],
//       },
//       sourceFilterId: 'sourceFilterId',
//       title: 'title',
//       type: 'type',
//     },
//     relativeDateTime: {
//       commitMode: 'commitMode',
//       displayOptions: {
//         dateTimeFormat: 'dateTimeFormat',
//         infoIconLabelOptions: {
//           infoIconText: 'infoIconText',
//           visibility: 'visibility',
//         },
//         titleOptions: {
//           customLabel: 'customLabel',
//           fontConfiguration: {
//             fontColor: 'fontColor',
//             fontDecoration: 'fontDecoration',
//             fontFamily: 'fontFamily',
//             fontSize: {
//               absolute: 'absolute',
//               relative: 'relative',
//             },
//             fontStyle: 'fontStyle',
//             fontWeight: {
//               name: 'name',
//             },
//           },
//           visibility: 'visibility',
//         },
//       },
//       filterControlId: 'filterControlId',
//       sourceFilterId: 'sourceFilterId',
//       title: 'title',
//     },
//     slider: {
//       displayOptions: {
//         infoIconLabelOptions: {
//           infoIconText: 'infoIconText',
//           visibility: 'visibility',
//         },
//         titleOptions: {
//           customLabel: 'customLabel',
//           fontConfiguration: {
//             fontColor: 'fontColor',
//             fontDecoration: 'fontDecoration',
//             fontFamily: 'fontFamily',
//             fontSize: {
//               absolute: 'absolute',
//               relative: 'relative',
//             },
//             fontStyle: 'fontStyle',
//             fontWeight: {
//               name: 'name',
//             },
//           },
//           visibility: 'visibility',
//         },
//       },
//       filterControlId: 'filterControlId',
//       maximumValue: 123,
//       minimumValue: 123,
//       sourceFilterId: 'sourceFilterId',
//       stepSize: 123,
//       title: 'title',
//       type: 'type',
//     },
//     textArea: {
//       delimiter: 'delimiter',
//       displayOptions: {
//         infoIconLabelOptions: {
//           infoIconText: 'infoIconText',
//           visibility: 'visibility',
//         },
//         placeholderOptions: {
//           visibility: 'visibility',
//         },
//         titleOptions: {
//           customLabel: 'customLabel',
//           fontConfiguration: {
//             fontColor: 'fontColor',
//             fontDecoration: 'fontDecoration',
//             fontFamily: 'fontFamily',
//             fontSize: {
//               absolute: 'absolute',
//               relative: 'relative',
//             },
//             fontStyle: 'fontStyle',
//             fontWeight: {
//               name: 'name',
//             },
//           },
//           visibility: 'visibility',
//         },
//       },
//       filterControlId: 'filterControlId',
//       sourceFilterId: 'sourceFilterId',
//       title: 'title',
//     },
//     textField: {
//       displayOptions: {
//         infoIconLabelOptions: {
//           infoIconText: 'infoIconText',
//           visibility: 'visibility',
//         },
//         placeholderOptions: {
//           visibility: 'visibility',
//         },
//         titleOptions: {
//           customLabel: 'customLabel',
//           fontConfiguration: {
//             fontColor: 'fontColor',
//             fontDecoration: 'fontDecoration',
//             fontFamily: 'fontFamily',
//             fontSize: {
//               absolute: 'absolute',
//               relative: 'relative',
//             },
//             fontStyle: 'fontStyle',
//             fontWeight: {
//               name: 'name',
//             },
//           },
//           visibility: 'visibility',
//         },
//       },
//       filterControlId: 'filterControlId',
//       sourceFilterId: 'sourceFilterId',
//       title: 'title',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filtercontrol.html
//
type CfnDashboardPropsMixin_FilterControlProperty struct {
	// A control from a filter that is scoped across more than one sheet.
	//
	// This represents your filter control on a sheet.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filtercontrol.html#cfn-quicksight-dashboard-filtercontrol-crosssheet
	//
	CrossSheet interface{} `field:"optional" json:"crossSheet" yaml:"crossSheet"`
	// A control from a date filter that is used to specify date and time.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filtercontrol.html#cfn-quicksight-dashboard-filtercontrol-datetimepicker
	//
	DateTimePicker interface{} `field:"optional" json:"dateTimePicker" yaml:"dateTimePicker"`
	// A control to display a dropdown list with buttons that are used to select a single value.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filtercontrol.html#cfn-quicksight-dashboard-filtercontrol-dropdown
	//
	Dropdown interface{} `field:"optional" json:"dropdown" yaml:"dropdown"`
	// A control to display a list of buttons or boxes.
	//
	// This is used to select either a single value or multiple values.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filtercontrol.html#cfn-quicksight-dashboard-filtercontrol-list
	//
	List interface{} `field:"optional" json:"list" yaml:"list"`
	// A control from a date filter that is used to specify the relative date.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filtercontrol.html#cfn-quicksight-dashboard-filtercontrol-relativedatetime
	//
	RelativeDateTime interface{} `field:"optional" json:"relativeDateTime" yaml:"relativeDateTime"`
	// A control to display a horizontal toggle bar.
	//
	// This is used to change a value by sliding the toggle.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filtercontrol.html#cfn-quicksight-dashboard-filtercontrol-slider
	//
	Slider interface{} `field:"optional" json:"slider" yaml:"slider"`
	// A control to display a text box that is used to enter multiple entries.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filtercontrol.html#cfn-quicksight-dashboard-filtercontrol-textarea
	//
	TextArea interface{} `field:"optional" json:"textArea" yaml:"textArea"`
	// A control to display a text box that is used to enter a single entry.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filtercontrol.html#cfn-quicksight-dashboard-filtercontrol-textfield
	//
	TextField interface{} `field:"optional" json:"textField" yaml:"textField"`
}

