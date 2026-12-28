package awsquicksight


// The cell conditional formatting option for a pivot table.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const pivotTableCellConditionalFormattingProperty: quicksight.CfnTemplatePropsMixin.PivotTableCellConditionalFormattingProperty = {
//     fieldId: 'fieldId',
//     scope: {
//       role: 'role',
//     },
//     scopes: [{
//       role: 'role',
//     }],
//     textFormat: {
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
//       icon: {
//         customCondition: {
//           color: 'color',
//           displayConfiguration: {
//             iconDisplayOption: 'iconDisplayOption',
//           },
//           expression: 'expression',
//           iconOptions: {
//             icon: 'icon',
//             unicodeIcon: 'unicodeIcon',
//           },
//         },
//         iconSet: {
//           expression: 'expression',
//           iconSetType: 'iconSetType',
//         },
//       },
//       textColor: {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-pivottablecellconditionalformatting.html
//
type CfnTemplatePropsMixin_PivotTableCellConditionalFormattingProperty struct {
	// The field ID of the cell for conditional formatting.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-pivottablecellconditionalformatting.html#cfn-quicksight-template-pivottablecellconditionalformatting-fieldid
	//
	FieldId *string `field:"optional" json:"fieldId" yaml:"fieldId"`
	// The scope of the cell for conditional formatting.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-pivottablecellconditionalformatting.html#cfn-quicksight-template-pivottablecellconditionalformatting-scope
	//
	Scope interface{} `field:"optional" json:"scope" yaml:"scope"`
	// A list of cell scopes for conditional formatting.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-pivottablecellconditionalformatting.html#cfn-quicksight-template-pivottablecellconditionalformatting-scopes
	//
	Scopes interface{} `field:"optional" json:"scopes" yaml:"scopes"`
	// The text format of the cell for conditional formatting.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-pivottablecellconditionalformatting.html#cfn-quicksight-template-pivottablecellconditionalformatting-textformat
	//
	TextFormat interface{} `field:"optional" json:"textFormat" yaml:"textFormat"`
}

