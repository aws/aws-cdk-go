package awsquicksight


// Configuration for the semantic model that defines how prepared data is structured for analysis and reporting.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//
//   declare const tagRuleConfigurations: any;
//   const semanticModelConfigurationProperty: quicksight.CfnDataSetPropsMixin.SemanticModelConfigurationProperty = {
//     semanticMetadata: [{
//       customInstructions: [{
//         inlineCustomInstruction: {
//           instructionText: 'instructionText',
//           uploadedDocumentMetadata: {
//             name: 'name',
//           },
//         },
//       }],
//       description: {
//         text: 'text',
//       },
//     }],
//     tableMap: {
//       tableMapKey: {
//         alias: 'alias',
//         destinationTableId: 'destinationTableId',
//         rowLevelPermissionConfiguration: {
//           rowLevelPermissionDataSet: {
//             arn: 'arn',
//             formatVersion: 'formatVersion',
//             namespace: 'namespace',
//             permissionPolicy: 'permissionPolicy',
//             status: 'status',
//           },
//           tagConfiguration: {
//             status: 'status',
//             tagRuleConfigurations: tagRuleConfigurations,
//             tagRules: [{
//               columnName: 'columnName',
//               matchAllValue: 'matchAllValue',
//               tagKey: 'tagKey',
//               tagMultiValueDelimiter: 'tagMultiValueDelimiter',
//             }],
//           },
//         },
//         semanticMetadata: {
//           columnMetadata: [{
//             columnNames: ['columnNames'],
//             columnProperties: [{
//               additionalNotes: {
//                 text: 'text',
//               },
//               description: {
//                 text: 'text',
//               },
//               semanticType: {
//                 geographicalRole: 'geographicalRole',
//               },
//             }],
//           }],
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-semanticmodelconfiguration.html
//
type CfnDataSetPropsMixin_SemanticModelConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-semanticmodelconfiguration.html#cfn-quicksight-dataset-semanticmodelconfiguration-semanticmetadata
	//
	SemanticMetadata interface{} `field:"optional" json:"semanticMetadata" yaml:"semanticMetadata"`
	// A map of semantic tables that define the analytical structure.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-semanticmodelconfiguration.html#cfn-quicksight-dataset-semanticmodelconfiguration-tablemap
	//
	TableMap interface{} `field:"optional" json:"tableMap" yaml:"tableMap"`
}

