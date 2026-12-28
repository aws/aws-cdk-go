package awsquicksight


// The default options that correspond to the `List` filter control type.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const defaultFilterListControlOptionsProperty: quicksight.CfnDashboardPropsMixin.DefaultFilterListControlOptionsProperty = {
//     displayOptions: {
//       infoIconLabelOptions: {
//         infoIconText: 'infoIconText',
//         visibility: 'visibility',
//       },
//       searchOptions: {
//         visibility: 'visibility',
//       },
//       selectAllOptions: {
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
//     selectableValues: {
//       values: ['values'],
//     },
//     type: 'type',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultfilterlistcontroloptions.html
//
type CfnDashboardPropsMixin_DefaultFilterListControlOptionsProperty struct {
	// The display options of a control.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultfilterlistcontroloptions.html#cfn-quicksight-dashboard-defaultfilterlistcontroloptions-displayoptions
	//
	DisplayOptions interface{} `field:"optional" json:"displayOptions" yaml:"displayOptions"`
	// A list of selectable values that are used in a control.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultfilterlistcontroloptions.html#cfn-quicksight-dashboard-defaultfilterlistcontroloptions-selectablevalues
	//
	SelectableValues interface{} `field:"optional" json:"selectableValues" yaml:"selectableValues"`
	// The type of the `DefaultFilterListControlOptions` . Choose one of the following options:.
	//
	// - `MULTI_SELECT` : The user can select multiple entries from the list.
	// - `SINGLE_SELECT` : The user can select a single entry from the list.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultfilterlistcontroloptions.html#cfn-quicksight-dashboard-defaultfilterlistcontroloptions-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

