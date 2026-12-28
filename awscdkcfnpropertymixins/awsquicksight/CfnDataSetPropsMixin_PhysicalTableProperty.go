package awsquicksight


// A view of a data source that contains information about the shape of the data in the underlying source.
//
// This is a variant type structure. For this structure to be valid, only one of the attributes can be non-null.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const physicalTableProperty: quicksight.CfnDataSetPropsMixin.PhysicalTableProperty = {
//     customSql: {
//       columns: [{
//         id: 'id',
//         name: 'name',
//         subType: 'subType',
//         type: 'type',
//       }],
//       dataSourceArn: 'dataSourceArn',
//       name: 'name',
//       sqlQuery: 'sqlQuery',
//     },
//     relationalTable: {
//       catalog: 'catalog',
//       dataSourceArn: 'dataSourceArn',
//       inputColumns: [{
//         id: 'id',
//         name: 'name',
//         subType: 'subType',
//         type: 'type',
//       }],
//       name: 'name',
//       schema: 'schema',
//     },
//     s3Source: {
//       dataSourceArn: 'dataSourceArn',
//       inputColumns: [{
//         id: 'id',
//         name: 'name',
//         subType: 'subType',
//         type: 'type',
//       }],
//       uploadSettings: {
//         containsHeader: false,
//         delimiter: 'delimiter',
//         format: 'format',
//         startFromRow: 123,
//         textQualifier: 'textQualifier',
//       },
//     },
//     saaSTable: {
//       dataSourceArn: 'dataSourceArn',
//       inputColumns: [{
//         id: 'id',
//         name: 'name',
//         subType: 'subType',
//         type: 'type',
//       }],
//       tablePath: [{
//         id: 'id',
//         name: 'name',
//       }],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-physicaltable.html
//
type CfnDataSetPropsMixin_PhysicalTableProperty struct {
	// A physical table type built from the results of the custom SQL query.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-physicaltable.html#cfn-quicksight-dataset-physicaltable-customsql
	//
	CustomSql interface{} `field:"optional" json:"customSql" yaml:"customSql"`
	// A physical table type for relational data sources.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-physicaltable.html#cfn-quicksight-dataset-physicaltable-relationaltable
	//
	RelationalTable interface{} `field:"optional" json:"relationalTable" yaml:"relationalTable"`
	// A physical table type for as S3 data source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-physicaltable.html#cfn-quicksight-dataset-physicaltable-s3source
	//
	S3Source interface{} `field:"optional" json:"s3Source" yaml:"s3Source"`
	// A physical table type for Software-as-a-Service (SaaS) sources.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-physicaltable.html#cfn-quicksight-dataset-physicaltable-saastable
	//
	SaaSTable interface{} `field:"optional" json:"saaSTable" yaml:"saaSTable"`
}

