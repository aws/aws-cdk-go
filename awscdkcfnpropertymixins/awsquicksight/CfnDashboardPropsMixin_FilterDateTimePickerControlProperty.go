package awsquicksight


// A control from a date filter that is used to specify date and time.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const filterDateTimePickerControlProperty: quicksight.CfnDashboardPropsMixin.FilterDateTimePickerControlProperty = {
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
//     filterControlId: 'filterControlId',
//     sourceFilterId: 'sourceFilterId',
//     title: 'title',
//     type: 'type',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filterdatetimepickercontrol.html
//
type CfnDashboardPropsMixin_FilterDateTimePickerControlProperty struct {
	// The visibility configurationof the Apply button on a `DateTimePickerControl` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filterdatetimepickercontrol.html#cfn-quicksight-dashboard-filterdatetimepickercontrol-commitmode
	//
	CommitMode *string `field:"optional" json:"commitMode" yaml:"commitMode"`
	// The display options of a control.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filterdatetimepickercontrol.html#cfn-quicksight-dashboard-filterdatetimepickercontrol-displayoptions
	//
	DisplayOptions interface{} `field:"optional" json:"displayOptions" yaml:"displayOptions"`
	// The ID of the `FilterDateTimePickerControl` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filterdatetimepickercontrol.html#cfn-quicksight-dashboard-filterdatetimepickercontrol-filtercontrolid
	//
	FilterControlId *string `field:"optional" json:"filterControlId" yaml:"filterControlId"`
	// The source filter ID of the `FilterDateTimePickerControl` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filterdatetimepickercontrol.html#cfn-quicksight-dashboard-filterdatetimepickercontrol-sourcefilterid
	//
	SourceFilterId *string `field:"optional" json:"sourceFilterId" yaml:"sourceFilterId"`
	// The title of the `FilterDateTimePickerControl` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filterdatetimepickercontrol.html#cfn-quicksight-dashboard-filterdatetimepickercontrol-title
	//
	Title *string `field:"optional" json:"title" yaml:"title"`
	// The type of the `FilterDropDownControl` . Choose one of the following options:.
	//
	// - `MULTI_SELECT` : The user can select multiple entries from a dropdown menu.
	// - `SINGLE_SELECT` : The user can select a single entry from a dropdown menu.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filterdatetimepickercontrol.html#cfn-quicksight-dashboard-filterdatetimepickercontrol-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

