package awsquicksight


// The control of a parameter that users can interact with in a dashboard or an analysis.
//
// This is a union type structure. For this structure to be valid, only one of the attributes can be defined.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const parameterControlProperty: quicksight.CfnDashboardPropsMixin.ParameterControlProperty = {
//     dateTimePicker: {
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
//       parameterControlId: 'parameterControlId',
//       sourceParameterName: 'sourceParameterName',
//       title: 'title',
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
//       parameterControlId: 'parameterControlId',
//       selectableValues: {
//         linkToDataSetColumn: {
//           columnName: 'columnName',
//           dataSetIdentifier: 'dataSetIdentifier',
//           topicIdentifier: 'topicIdentifier',
//         },
//         values: ['values'],
//       },
//       sourceParameterName: 'sourceParameterName',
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
//       parameterControlId: 'parameterControlId',
//       selectableValues: {
//         linkToDataSetColumn: {
//           columnName: 'columnName',
//           dataSetIdentifier: 'dataSetIdentifier',
//           topicIdentifier: 'topicIdentifier',
//         },
//         values: ['values'],
//       },
//       sourceParameterName: 'sourceParameterName',
//       title: 'title',
//       type: 'type',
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
//       maximumValue: 123,
//       minimumValue: 123,
//       parameterControlId: 'parameterControlId',
//       sourceParameterName: 'sourceParameterName',
//       stepSize: 123,
//       title: 'title',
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
//       parameterControlId: 'parameterControlId',
//       sourceParameterName: 'sourceParameterName',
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
//       parameterControlId: 'parameterControlId',
//       sourceParameterName: 'sourceParameterName',
//       title: 'title',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-parametercontrol.html
//
type CfnDashboardPropsMixin_ParameterControlProperty struct {
	// A control from a date parameter that specifies date and time.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-parametercontrol.html#cfn-quicksight-dashboard-parametercontrol-datetimepicker
	//
	DateTimePicker interface{} `field:"optional" json:"dateTimePicker" yaml:"dateTimePicker"`
	// A control to display a dropdown list with buttons that are used to select a single value.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-parametercontrol.html#cfn-quicksight-dashboard-parametercontrol-dropdown
	//
	Dropdown interface{} `field:"optional" json:"dropdown" yaml:"dropdown"`
	// A control to display a list with buttons or boxes that are used to select either a single value or multiple values.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-parametercontrol.html#cfn-quicksight-dashboard-parametercontrol-list
	//
	List interface{} `field:"optional" json:"list" yaml:"list"`
	// A control to display a horizontal toggle bar.
	//
	// This is used to change a value by sliding the toggle.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-parametercontrol.html#cfn-quicksight-dashboard-parametercontrol-slider
	//
	Slider interface{} `field:"optional" json:"slider" yaml:"slider"`
	// A control to display a text box that is used to enter multiple entries.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-parametercontrol.html#cfn-quicksight-dashboard-parametercontrol-textarea
	//
	TextArea interface{} `field:"optional" json:"textArea" yaml:"textArea"`
	// A control to display a text box that is used to enter a single entry.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-parametercontrol.html#cfn-quicksight-dashboard-parametercontrol-textfield
	//
	TextField interface{} `field:"optional" json:"textField" yaml:"textField"`
}

