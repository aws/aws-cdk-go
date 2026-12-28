package awsquicksight


// The collapse state options for the pivot table field options.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const pivotTableFieldCollapseStateOptionProperty: quicksight.CfnDashboardPropsMixin.PivotTableFieldCollapseStateOptionProperty = {
//     state: 'state',
//     target: {
//       fieldDataPathValues: [{
//         dataPathType: {
//           pivotTableDataPathType: 'pivotTableDataPathType',
//         },
//         fieldId: 'fieldId',
//         fieldValue: 'fieldValue',
//       }],
//       fieldId: 'fieldId',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottablefieldcollapsestateoption.html
//
type CfnDashboardPropsMixin_PivotTableFieldCollapseStateOptionProperty struct {
	// The state of the field target of a pivot table. Choose one of the following options:.
	//
	// - `COLLAPSED`
	// - `EXPANDED`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottablefieldcollapsestateoption.html#cfn-quicksight-dashboard-pivottablefieldcollapsestateoption-state
	//
	State *string `field:"optional" json:"state" yaml:"state"`
	// A tagged-union object that sets the collapse state.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottablefieldcollapsestateoption.html#cfn-quicksight-dashboard-pivottablefieldcollapsestateoption-target
	//
	Target interface{} `field:"optional" json:"target" yaml:"target"`
}

