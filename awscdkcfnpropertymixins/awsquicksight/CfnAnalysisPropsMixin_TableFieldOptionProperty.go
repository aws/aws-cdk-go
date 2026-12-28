package awsquicksight


// The options for a table field.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const tableFieldOptionProperty: quicksight.CfnAnalysisPropsMixin.TableFieldOptionProperty = {
//     customLabel: 'customLabel',
//     fieldId: 'fieldId',
//     urlStyling: {
//       imageConfiguration: {
//         sizingOptions: {
//           tableCellImageScalingConfiguration: 'tableCellImageScalingConfiguration',
//         },
//       },
//       linkConfiguration: {
//         content: {
//           customIconContent: {
//             icon: 'icon',
//           },
//           customTextContent: {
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
//             value: 'value',
//           },
//         },
//         target: 'target',
//       },
//     },
//     visibility: 'visibility',
//     width: 'width',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-tablefieldoption.html
//
type CfnAnalysisPropsMixin_TableFieldOptionProperty struct {
	// The custom label for a table field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-tablefieldoption.html#cfn-quicksight-analysis-tablefieldoption-customlabel
	//
	CustomLabel *string `field:"optional" json:"customLabel" yaml:"customLabel"`
	// The field ID for a table field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-tablefieldoption.html#cfn-quicksight-analysis-tablefieldoption-fieldid
	//
	FieldId *string `field:"optional" json:"fieldId" yaml:"fieldId"`
	// The URL configuration for a table field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-tablefieldoption.html#cfn-quicksight-analysis-tablefieldoption-urlstyling
	//
	UrlStyling interface{} `field:"optional" json:"urlStyling" yaml:"urlStyling"`
	// The visibility of a table field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-tablefieldoption.html#cfn-quicksight-analysis-tablefieldoption-visibility
	//
	Visibility *string `field:"optional" json:"visibility" yaml:"visibility"`
	// The width for a table field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-tablefieldoption.html#cfn-quicksight-analysis-tablefieldoption-width
	//
	Width *string `field:"optional" json:"width" yaml:"width"`
}

