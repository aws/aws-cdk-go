package awsquicksight


// The default options that correspond to the filter control type of a `DateTimePicker` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const defaultDateTimePickerControlOptionsProperty: quicksight.CfnDashboardPropsMixin.DefaultDateTimePickerControlOptionsProperty = {
//     commitMode: 'commitMode',
//     displayOptions: {
//       dateIconVisibility: 'dateIconVisibility',
//       dateTimeFormat: 'dateTimeFormat',
//       helperTextVisibility: 'helperTextVisibility',
//       infoIconLabelOptions: {
//         infoIconText: 'infoIconText',
//         visibility: 'visibility',
//       },
//       titleOptions: {
//         customLabel: 'customLabel',
//         fontConfiguration: {
//           fontColor: 'fontColor',
//           fontDecoration: 'fontDecoration',
//           fontFamily: 'fontFamily',
//           fontSize: {
//             absolute: 'absolute',
//             relative: 'relative',
//           },
//           fontStyle: 'fontStyle',
//           fontWeight: {
//             name: 'name',
//           },
//         },
//         visibility: 'visibility',
//       },
//     },
//     type: 'type',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultdatetimepickercontroloptions.html
//
type CfnDashboardPropsMixin_DefaultDateTimePickerControlOptionsProperty struct {
	// The visibility configuration of the Apply button on a `DateTimePickerControl` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultdatetimepickercontroloptions.html#cfn-quicksight-dashboard-defaultdatetimepickercontroloptions-commitmode
	//
	CommitMode *string `field:"optional" json:"commitMode" yaml:"commitMode"`
	// The display options of a control.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultdatetimepickercontroloptions.html#cfn-quicksight-dashboard-defaultdatetimepickercontroloptions-displayoptions
	//
	DisplayOptions interface{} `field:"optional" json:"displayOptions" yaml:"displayOptions"`
	// The date time picker type of the `DefaultDateTimePickerControlOptions` . Choose one of the following options:.
	//
	// - `SINGLE_VALUED` : The filter condition is a fixed date.
	// - `DATE_RANGE` : The filter condition is a date time range.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultdatetimepickercontroloptions.html#cfn-quicksight-dashboard-defaultdatetimepickercontroloptions-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

