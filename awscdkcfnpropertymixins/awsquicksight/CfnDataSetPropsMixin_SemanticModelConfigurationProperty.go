package awsquicksight


// Configuration for the semantic model that defines how prepared data is structured for analysis and reporting.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var tagRuleConfigurations interface{}
//
//   semanticModelConfigurationProperty := &SemanticModelConfigurationProperty{
//   	SemanticMetadata: &[]interface{}{
//   		&DataSetSemanticMetadataProperty{
//   			CustomInstructions: &[]interface{}{
//   				&CustomInstructionProperty{
//   					InlineCustomInstruction: &InlineCustomInstructionProperty{
//   						InstructionText: jsii.String("instructionText"),
//   						UploadedDocumentMetadata: &UploadedDocumentMetadataProperty{
//   							Name: jsii.String("name"),
//   						},
//   					},
//   				},
//   			},
//   			Description: &DataSetSemanticDescriptionProperty{
//   				Text: jsii.String("text"),
//   			},
//   		},
//   	},
//   	TableMap: map[string]interface{}{
//   		"tableMapKey": &SemanticTableProperty{
//   			Alias: jsii.String("alias"),
//   			DestinationTableId: jsii.String("destinationTableId"),
//   			RowLevelPermissionConfiguration: &RowLevelPermissionConfigurationProperty{
//   				RowLevelPermissionDataSet: &RowLevelPermissionDataSetProperty{
//   					Arn: jsii.String("arn"),
//   					FormatVersion: jsii.String("formatVersion"),
//   					Namespace: jsii.String("namespace"),
//   					PermissionPolicy: jsii.String("permissionPolicy"),
//   					Status: jsii.String("status"),
//   				},
//   				TagConfiguration: &RowLevelPermissionTagConfigurationProperty{
//   					Status: jsii.String("status"),
//   					TagRuleConfigurations: tagRuleConfigurations,
//   					TagRules: &[]interface{}{
//   						&RowLevelPermissionTagRuleProperty{
//   							ColumnName: jsii.String("columnName"),
//   							MatchAllValue: jsii.String("matchAllValue"),
//   							TagKey: jsii.String("tagKey"),
//   							TagMultiValueDelimiter: jsii.String("tagMultiValueDelimiter"),
//   						},
//   					},
//   				},
//   			},
//   			SemanticMetadata: &TableSemanticMetadataProperty{
//   				ColumnMetadata: &[]interface{}{
//   					&SharedColumnSemanticMetadataProperty{
//   						ColumnNames: &[]*string{
//   							jsii.String("columnNames"),
//   						},
//   						ColumnProperties: &[]interface{}{
//   							&ColumnSemanticPropertyProperty{
//   								AdditionalNotes: &AdditionalNotesProperty{
//   									Text: jsii.String("text"),
//   								},
//   								Description: &ColumnDescriptionProperty{
//   									Text: jsii.String("text"),
//   								},
//   								SemanticType: &ColumnSemanticTypeProperty{
//   									GeographicalRole: jsii.String("geographicalRole"),
//   								},
//   							},
//   						},
//   					},
//   				},
//   			},
//   		},
//   	},
//   }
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

