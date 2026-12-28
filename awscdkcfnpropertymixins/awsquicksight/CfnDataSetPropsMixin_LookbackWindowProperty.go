package awsquicksight


// The lookback window setup of an incremental refresh configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const lookbackWindowProperty: quicksight.CfnDataSetPropsMixin.LookbackWindowProperty = {
//     columnName: 'columnName',
//     size: 123,
//     sizeUnit: 'sizeUnit',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-lookbackwindow.html
//
type CfnDataSetPropsMixin_LookbackWindowProperty struct {
	// The name of the lookback window column.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-lookbackwindow.html#cfn-quicksight-dataset-lookbackwindow-columnname
	//
	ColumnName *string `field:"optional" json:"columnName" yaml:"columnName"`
	// The lookback window column size.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-lookbackwindow.html#cfn-quicksight-dataset-lookbackwindow-size
	//
	// Default: - 0.
	//
	Size *float64 `field:"optional" json:"size" yaml:"size"`
	// The size unit that is used for the lookback window column.
	//
	// Valid values for this structure are `HOUR` , `DAY` , and `WEEK` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-lookbackwindow.html#cfn-quicksight-dataset-lookbackwindow-sizeunit
	//
	SizeUnit *string `field:"optional" json:"sizeUnit" yaml:"sizeUnit"`
}

