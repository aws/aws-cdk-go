package awsquicksight


// The column option of the transposed table.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const transposedTableOptionProperty: quicksight.CfnDashboardPropsMixin.TransposedTableOptionProperty = {
//     columnIndex: 123,
//     columnType: 'columnType',
//     columnWidth: 'columnWidth',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-transposedtableoption.html
//
type CfnDashboardPropsMixin_TransposedTableOptionProperty struct {
	// The index of a columns in a transposed table.
	//
	// The index range is 0-9999.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-transposedtableoption.html#cfn-quicksight-dashboard-transposedtableoption-columnindex
	//
	ColumnIndex *float64 `field:"optional" json:"columnIndex" yaml:"columnIndex"`
	// The column type of the column in a transposed table. Choose one of the following options:.
	//
	// - `ROW_HEADER_COLUMN` : Refers to the leftmost column of the row header in the transposed table.
	// - `VALUE_COLUMN` : Refers to all value columns in the transposed table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-transposedtableoption.html#cfn-quicksight-dashboard-transposedtableoption-columntype
	//
	ColumnType *string `field:"optional" json:"columnType" yaml:"columnType"`
	// The width of a column in a transposed table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-transposedtableoption.html#cfn-quicksight-dashboard-transposedtableoption-columnwidth
	//
	ColumnWidth *string `field:"optional" json:"columnWidth" yaml:"columnWidth"`
}

