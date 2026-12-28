package awsquicksight


// A source table that provides initial data from either a physical table or parent dataset.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const sourceTableProperty: quicksight.CfnDataSetPropsMixin.SourceTableProperty = {
//     dataSet: {
//       dataSetArn: 'dataSetArn',
//       inputColumns: [{
//         id: 'id',
//         name: 'name',
//         subType: 'subType',
//         type: 'type',
//       }],
//     },
//     physicalTableId: 'physicalTableId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-sourcetable.html
//
type CfnDataSetPropsMixin_SourceTableProperty struct {
	// A parent dataset that serves as the data source instead of a physical table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-sourcetable.html#cfn-quicksight-dataset-sourcetable-dataset
	//
	DataSet interface{} `field:"optional" json:"dataSet" yaml:"dataSet"`
	// The identifier of the physical table that serves as the data source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-sourcetable.html#cfn-quicksight-dataset-sourcetable-physicaltableid
	//
	PhysicalTableId *string `field:"optional" json:"physicalTableId" yaml:"physicalTableId"`
}

