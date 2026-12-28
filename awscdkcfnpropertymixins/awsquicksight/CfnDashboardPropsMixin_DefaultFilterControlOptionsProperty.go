package awsquicksight


// The option that corresponds to the control type of the filter.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const defaultFilterControlOptionsProperty: quicksight.CfnDashboardPropsMixin.DefaultFilterControlOptionsProperty = {
//     defaultDateTimePickerOptions: {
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
//       type: 'type',
//     },
//     defaultDropdownOptions: {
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
//       selectableValues: {
//         values: ['values'],
//       },
//       type: 'type',
//     },
//     defaultListOptions: {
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
//       selectableValues: {
//         values: ['values'],
//       },
//       type: 'type',
//     },
//     defaultRelativeDateTimeOptions: {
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
//     },
//     defaultSliderOptions: {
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
//       stepSize: 123,
//       type: 'type',
//     },
//     defaultTextAreaOptions: {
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
//     },
//     defaultTextFieldOptions: {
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
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultfiltercontroloptions.html
//
type CfnDashboardPropsMixin_DefaultFilterControlOptionsProperty struct {
	// The default options that correspond to the filter control type of a `DateTimePicker` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultfiltercontroloptions.html#cfn-quicksight-dashboard-defaultfiltercontroloptions-defaultdatetimepickeroptions
	//
	DefaultDateTimePickerOptions interface{} `field:"optional" json:"defaultDateTimePickerOptions" yaml:"defaultDateTimePickerOptions"`
	// The default options that correspond to the `Dropdown` filter control type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultfiltercontroloptions.html#cfn-quicksight-dashboard-defaultfiltercontroloptions-defaultdropdownoptions
	//
	DefaultDropdownOptions interface{} `field:"optional" json:"defaultDropdownOptions" yaml:"defaultDropdownOptions"`
	// The default options that correspond to the `List` filter control type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultfiltercontroloptions.html#cfn-quicksight-dashboard-defaultfiltercontroloptions-defaultlistoptions
	//
	DefaultListOptions interface{} `field:"optional" json:"defaultListOptions" yaml:"defaultListOptions"`
	// The default options that correspond to the `RelativeDateTime` filter control type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultfiltercontroloptions.html#cfn-quicksight-dashboard-defaultfiltercontroloptions-defaultrelativedatetimeoptions
	//
	DefaultRelativeDateTimeOptions interface{} `field:"optional" json:"defaultRelativeDateTimeOptions" yaml:"defaultRelativeDateTimeOptions"`
	// The default options that correspond to the `Slider` filter control type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultfiltercontroloptions.html#cfn-quicksight-dashboard-defaultfiltercontroloptions-defaultslideroptions
	//
	DefaultSliderOptions interface{} `field:"optional" json:"defaultSliderOptions" yaml:"defaultSliderOptions"`
	// The default options that correspond to the `TextArea` filter control type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultfiltercontroloptions.html#cfn-quicksight-dashboard-defaultfiltercontroloptions-defaulttextareaoptions
	//
	DefaultTextAreaOptions interface{} `field:"optional" json:"defaultTextAreaOptions" yaml:"defaultTextAreaOptions"`
	// The default options that correspond to the `TextField` filter control type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultfiltercontroloptions.html#cfn-quicksight-dashboard-defaultfiltercontroloptions-defaulttextfieldoptions
	//
	DefaultTextFieldOptions interface{} `field:"optional" json:"defaultTextFieldOptions" yaml:"defaultTextFieldOptions"`
}

