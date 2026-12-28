package awsquicksight


// A control to display a text box that is used to enter a single entry.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const parameterTextFieldControlProperty: quicksight.CfnDashboardPropsMixin.ParameterTextFieldControlProperty = {
//     displayOptions: {
//       infoIconLabelOptions: {
//         infoIconText: 'infoIconText',
//         visibility: 'visibility',
//       },
//       placeholderOptions: {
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
//     parameterControlId: 'parameterControlId',
//     sourceParameterName: 'sourceParameterName',
//     title: 'title',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-parametertextfieldcontrol.html
//
type CfnDashboardPropsMixin_ParameterTextFieldControlProperty struct {
	// The display options of a control.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-parametertextfieldcontrol.html#cfn-quicksight-dashboard-parametertextfieldcontrol-displayoptions
	//
	DisplayOptions interface{} `field:"optional" json:"displayOptions" yaml:"displayOptions"`
	// The ID of the `ParameterTextFieldControl` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-parametertextfieldcontrol.html#cfn-quicksight-dashboard-parametertextfieldcontrol-parametercontrolid
	//
	ParameterControlId *string `field:"optional" json:"parameterControlId" yaml:"parameterControlId"`
	// The source parameter name of the `ParameterTextFieldControl` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-parametertextfieldcontrol.html#cfn-quicksight-dashboard-parametertextfieldcontrol-sourceparametername
	//
	SourceParameterName *string `field:"optional" json:"sourceParameterName" yaml:"sourceParameterName"`
	// The title of the `ParameterTextFieldControl` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-parametertextfieldcontrol.html#cfn-quicksight-dashboard-parametertextfieldcontrol-title
	//
	Title *string `field:"optional" json:"title" yaml:"title"`
}

