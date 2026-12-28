package awsquicksight


// The conditional formatting that determines the shape of the filled map.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const filledMapShapeConditionalFormattingProperty: quicksight.CfnDashboardPropsMixin.FilledMapShapeConditionalFormattingProperty = {
//     fieldId: 'fieldId',
//     format: {
//       backgroundColor: {
//         gradient: {
//           color: {
//             stops: [{
//               color: 'color',
//               dataValue: 123,
//               gradientOffset: 123,
//             }],
//           },
//           expression: 'expression',
//         },
//         solid: {
//           color: 'color',
//           expression: 'expression',
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filledmapshapeconditionalformatting.html
//
type CfnDashboardPropsMixin_FilledMapShapeConditionalFormattingProperty struct {
	// The field ID of the filled map shape.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filledmapshapeconditionalformatting.html#cfn-quicksight-dashboard-filledmapshapeconditionalformatting-fieldid
	//
	FieldId *string `field:"optional" json:"fieldId" yaml:"fieldId"`
	// The conditional formatting that determines the background color of a filled map's shape.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-filledmapshapeconditionalformatting.html#cfn-quicksight-dashboard-filledmapshapeconditionalformatting-format
	//
	Format interface{} `field:"optional" json:"format" yaml:"format"`
}

