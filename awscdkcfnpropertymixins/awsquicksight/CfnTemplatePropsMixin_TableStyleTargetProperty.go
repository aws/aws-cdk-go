package awsquicksight


// The table style target.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const tableStyleTargetProperty: quicksight.CfnTemplatePropsMixin.TableStyleTargetProperty = {
//     cellType: 'cellType',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-tablestyletarget.html
//
type CfnTemplatePropsMixin_TableStyleTargetProperty struct {
	// The cell type of the table style target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-tablestyletarget.html#cfn-quicksight-template-tablestyletarget-celltype
	//
	CellType *string `field:"optional" json:"cellType" yaml:"cellType"`
}

