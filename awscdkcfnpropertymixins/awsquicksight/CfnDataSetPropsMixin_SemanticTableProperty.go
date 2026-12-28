package awsquicksight


// A semantic table that represents the final analytical structure of the data.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//
//   declare const tagRuleConfigurations: any;
//   const semanticTableProperty: quicksight.CfnDataSetPropsMixin.SemanticTableProperty = {
//     alias: 'alias',
//     destinationTableId: 'destinationTableId',
//     rowLevelPermissionConfiguration: {
//       rowLevelPermissionDataSet: {
//         arn: 'arn',
//         formatVersion: 'formatVersion',
//         namespace: 'namespace',
//         permissionPolicy: 'permissionPolicy',
//         status: 'status',
//       },
//       tagConfiguration: {
//         status: 'status',
//         tagRuleConfigurations: tagRuleConfigurations,
//         tagRules: [{
//           columnName: 'columnName',
//           matchAllValue: 'matchAllValue',
//           tagKey: 'tagKey',
//           tagMultiValueDelimiter: 'tagMultiValueDelimiter',
//         }],
//       },
//     },
//     semanticMetadata: {
//       columnMetadata: [{
//         columnNames: ['columnNames'],
//         columnProperties: [{
//           additionalNotes: {
//             text: 'text',
//           },
//           description: {
//             text: 'text',
//           },
//           semanticType: {
//             geographicalRole: 'geographicalRole',
//           },
//         }],
//       }],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-semantictable.html
//
type CfnDataSetPropsMixin_SemanticTableProperty struct {
	// Alias for the semantic table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-semantictable.html#cfn-quicksight-dataset-semantictable-alias
	//
	Alias *string `field:"optional" json:"alias" yaml:"alias"`
	// The identifier of the destination table from data preparation that provides data to this semantic table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-semantictable.html#cfn-quicksight-dataset-semantictable-destinationtableid
	//
	DestinationTableId *string `field:"optional" json:"destinationTableId" yaml:"destinationTableId"`
	// Configuration for row level security that control data access for this semantic table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-semantictable.html#cfn-quicksight-dataset-semantictable-rowlevelpermissionconfiguration
	//
	RowLevelPermissionConfiguration interface{} `field:"optional" json:"rowLevelPermissionConfiguration" yaml:"rowLevelPermissionConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-semantictable.html#cfn-quicksight-dataset-semantictable-semanticmetadata
	//
	SemanticMetadata interface{} `field:"optional" json:"semanticMetadata" yaml:"semanticMetadata"`
}

