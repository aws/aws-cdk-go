package awsquicksight


// The field options of a table visual.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const tableFieldOptionsProperty: quicksight.CfnDashboardPropsMixin.TableFieldOptionsProperty = {
//     order: ['order'],
//     pinnedFieldOptions: {
//       pinnedLeftFields: ['pinnedLeftFields'],
//     },
//     selectedFieldOptions: [{
//       customLabel: 'customLabel',
//       fieldId: 'fieldId',
//       urlStyling: {
//         imageConfiguration: {
//           sizingOptions: {
//             tableCellImageScalingConfiguration: 'tableCellImageScalingConfiguration',
//           },
//         },
//         linkConfiguration: {
//           content: {
//             customIconContent: {
//               icon: 'icon',
//             },
//             customTextContent: {
//               fontConfiguration: {
//                 fontColor: 'fontColor',
//                 fontDecoration: 'fontDecoration',
//                 fontFamily: 'fontFamily',
//                 fontSize: {
//                   absolute: 'absolute',
//                   relative: 'relative',
//                 },
//                 fontStyle: 'fontStyle',
//                 fontWeight: {
//                   name: 'name',
//                 },
//               },
//               value: 'value',
//             },
//           },
//           target: 'target',
//         },
//       },
//       visibility: 'visibility',
//       width: 'width',
//     }],
//     transposedTableOptions: [{
//       columnIndex: 123,
//       columnType: 'columnType',
//       columnWidth: 'columnWidth',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tablefieldoptions.html
//
type CfnDashboardPropsMixin_TableFieldOptionsProperty struct {
	// The order of the field IDs that are configured as field options for a table visual.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tablefieldoptions.html#cfn-quicksight-dashboard-tablefieldoptions-order
	//
	Order *[]*string `field:"optional" json:"order" yaml:"order"`
	// The settings for the pinned columns of a table visual.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tablefieldoptions.html#cfn-quicksight-dashboard-tablefieldoptions-pinnedfieldoptions
	//
	PinnedFieldOptions interface{} `field:"optional" json:"pinnedFieldOptions" yaml:"pinnedFieldOptions"`
	// The field options to be configured to a table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tablefieldoptions.html#cfn-quicksight-dashboard-tablefieldoptions-selectedfieldoptions
	//
	SelectedFieldOptions interface{} `field:"optional" json:"selectedFieldOptions" yaml:"selectedFieldOptions"`
	// The `TableOptions` of a transposed table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tablefieldoptions.html#cfn-quicksight-dashboard-tablefieldoptions-transposedtableoptions
	//
	TransposedTableOptions interface{} `field:"optional" json:"transposedTableOptions" yaml:"transposedTableOptions"`
}

