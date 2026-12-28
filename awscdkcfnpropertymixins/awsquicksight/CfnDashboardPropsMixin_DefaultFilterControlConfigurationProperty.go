package awsquicksight


// The default configuration for all dependent controls of the filter.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const defaultFilterControlConfigurationProperty: quicksight.CfnDashboardPropsMixin.DefaultFilterControlConfigurationProperty = {
//     controlOptions: {
//       defaultDateTimePickerOptions: {
//         commitMode: 'commitMode',
//         displayOptions: {
//           dateIconVisibility: 'dateIconVisibility',
//           dateTimeFormat: 'dateTimeFormat',
//           helperTextVisibility: 'helperTextVisibility',
//           infoIconLabelOptions: {
//             infoIconText: 'infoIconText',
//             visibility: 'visibility',
//           },
//           titleOptions: {
//             customLabel: 'customLabel',
//             fontConfiguration: {
//               fontColor: 'fontColor',
//               fontDecoration: 'fontDecoration',
//               fontFamily: 'fontFamily',
//               fontSize: {
//                 absolute: 'absolute',
//                 relative: 'relative',
//               },
//               fontStyle: 'fontStyle',
//               fontWeight: {
//                 name: 'name',
//               },
//             },
//             visibility: 'visibility',
//           },
//         },
//         type: 'type',
//       },
//       defaultDropdownOptions: {
//         commitMode: 'commitMode',
//         displayOptions: {
//           infoIconLabelOptions: {
//             infoIconText: 'infoIconText',
//             visibility: 'visibility',
//           },
//           selectAllOptions: {
//             visibility: 'visibility',
//           },
//           titleOptions: {
//             customLabel: 'customLabel',
//             fontConfiguration: {
//               fontColor: 'fontColor',
//               fontDecoration: 'fontDecoration',
//               fontFamily: 'fontFamily',
//               fontSize: {
//                 absolute: 'absolute',
//                 relative: 'relative',
//               },
//               fontStyle: 'fontStyle',
//               fontWeight: {
//                 name: 'name',
//               },
//             },
//             visibility: 'visibility',
//           },
//         },
//         selectableValues: {
//           values: ['values'],
//         },
//         type: 'type',
//       },
//       defaultListOptions: {
//         displayOptions: {
//           infoIconLabelOptions: {
//             infoIconText: 'infoIconText',
//             visibility: 'visibility',
//           },
//           searchOptions: {
//             visibility: 'visibility',
//           },
//           selectAllOptions: {
//             visibility: 'visibility',
//           },
//           titleOptions: {
//             customLabel: 'customLabel',
//             fontConfiguration: {
//               fontColor: 'fontColor',
//               fontDecoration: 'fontDecoration',
//               fontFamily: 'fontFamily',
//               fontSize: {
//                 absolute: 'absolute',
//                 relative: 'relative',
//               },
//               fontStyle: 'fontStyle',
//               fontWeight: {
//                 name: 'name',
//               },
//             },
//             visibility: 'visibility',
//           },
//         },
//         selectableValues: {
//           values: ['values'],
//         },
//         type: 'type',
//       },
//       defaultRelativeDateTimeOptions: {
//         commitMode: 'commitMode',
//         displayOptions: {
//           dateTimeFormat: 'dateTimeFormat',
//           infoIconLabelOptions: {
//             infoIconText: 'infoIconText',
//             visibility: 'visibility',
//           },
//           titleOptions: {
//             customLabel: 'customLabel',
//             fontConfiguration: {
//               fontColor: 'fontColor',
//               fontDecoration: 'fontDecoration',
//               fontFamily: 'fontFamily',
//               fontSize: {
//                 absolute: 'absolute',
//                 relative: 'relative',
//               },
//               fontStyle: 'fontStyle',
//               fontWeight: {
//                 name: 'name',
//               },
//             },
//             visibility: 'visibility',
//           },
//         },
//       },
//       defaultSliderOptions: {
//         displayOptions: {
//           infoIconLabelOptions: {
//             infoIconText: 'infoIconText',
//             visibility: 'visibility',
//           },
//           titleOptions: {
//             customLabel: 'customLabel',
//             fontConfiguration: {
//               fontColor: 'fontColor',
//               fontDecoration: 'fontDecoration',
//               fontFamily: 'fontFamily',
//               fontSize: {
//                 absolute: 'absolute',
//                 relative: 'relative',
//               },
//               fontStyle: 'fontStyle',
//               fontWeight: {
//                 name: 'name',
//               },
//             },
//             visibility: 'visibility',
//           },
//         },
//         maximumValue: 123,
//         minimumValue: 123,
//         stepSize: 123,
//         type: 'type',
//       },
//       defaultTextAreaOptions: {
//         delimiter: 'delimiter',
//         displayOptions: {
//           infoIconLabelOptions: {
//             infoIconText: 'infoIconText',
//             visibility: 'visibility',
//           },
//           placeholderOptions: {
//             visibility: 'visibility',
//           },
//           titleOptions: {
//             customLabel: 'customLabel',
//             fontConfiguration: {
//               fontColor: 'fontColor',
//               fontDecoration: 'fontDecoration',
//               fontFamily: 'fontFamily',
//               fontSize: {
//                 absolute: 'absolute',
//                 relative: 'relative',
//               },
//               fontStyle: 'fontStyle',
//               fontWeight: {
//                 name: 'name',
//               },
//             },
//             visibility: 'visibility',
//           },
//         },
//       },
//       defaultTextFieldOptions: {
//         displayOptions: {
//           infoIconLabelOptions: {
//             infoIconText: 'infoIconText',
//             visibility: 'visibility',
//           },
//           placeholderOptions: {
//             visibility: 'visibility',
//           },
//           titleOptions: {
//             customLabel: 'customLabel',
//             fontConfiguration: {
//               fontColor: 'fontColor',
//               fontDecoration: 'fontDecoration',
//               fontFamily: 'fontFamily',
//               fontSize: {
//                 absolute: 'absolute',
//                 relative: 'relative',
//               },
//               fontStyle: 'fontStyle',
//               fontWeight: {
//                 name: 'name',
//               },
//             },
//             visibility: 'visibility',
//           },
//         },
//       },
//     },
//     title: 'title',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultfiltercontrolconfiguration.html
//
type CfnDashboardPropsMixin_DefaultFilterControlConfigurationProperty struct {
	// The control option for the `DefaultFilterControlConfiguration` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultfiltercontrolconfiguration.html#cfn-quicksight-dashboard-defaultfiltercontrolconfiguration-controloptions
	//
	ControlOptions interface{} `field:"optional" json:"controlOptions" yaml:"controlOptions"`
	// The title of the `DefaultFilterControlConfiguration` .
	//
	// This title is shared by all controls that are tied to this filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultfiltercontrolconfiguration.html#cfn-quicksight-dashboard-defaultfiltercontrolconfiguration-title
	//
	Title *string `field:"optional" json:"title" yaml:"title"`
}

