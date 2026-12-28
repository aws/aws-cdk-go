package awsquicksight


// The field options for a pivot table visual.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const pivotTableFieldOptionsProperty: quicksight.CfnTemplatePropsMixin.PivotTableFieldOptionsProperty = {
//     collapseStateOptions: [{
//       state: 'state',
//       target: {
//         fieldDataPathValues: [{
//           dataPathType: {
//             pivotTableDataPathType: 'pivotTableDataPathType',
//           },
//           fieldId: 'fieldId',
//           fieldValue: 'fieldValue',
//         }],
//         fieldId: 'fieldId',
//       },
//     }],
//     dataPathOptions: [{
//       dataPathList: [{
//         dataPathType: {
//           pivotTableDataPathType: 'pivotTableDataPathType',
//         },
//         fieldId: 'fieldId',
//         fieldValue: 'fieldValue',
//       }],
//       width: 'width',
//     }],
//     selectedFieldOptions: [{
//       customLabel: 'customLabel',
//       fieldId: 'fieldId',
//       visibility: 'visibility',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-pivottablefieldoptions.html
//
type CfnTemplatePropsMixin_PivotTableFieldOptionsProperty struct {
	// The collapse state options for the pivot table field options.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-pivottablefieldoptions.html#cfn-quicksight-template-pivottablefieldoptions-collapsestateoptions
	//
	CollapseStateOptions interface{} `field:"optional" json:"collapseStateOptions" yaml:"collapseStateOptions"`
	// The data path options for the pivot table field options.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-pivottablefieldoptions.html#cfn-quicksight-template-pivottablefieldoptions-datapathoptions
	//
	DataPathOptions interface{} `field:"optional" json:"dataPathOptions" yaml:"dataPathOptions"`
	// The selected field options for the pivot table field options.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-pivottablefieldoptions.html#cfn-quicksight-template-pivottablefieldoptions-selectedfieldoptions
	//
	SelectedFieldOptions interface{} `field:"optional" json:"selectedFieldOptions" yaml:"selectedFieldOptions"`
}

