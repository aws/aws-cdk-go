package awscleanrooms


// A pointer to the dataset that underlies this table.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   tableReferenceProperty := &TableReferenceProperty{
//   	Athena: &AthenaTableReferenceProperty{
//   		DatabaseName: jsii.String("databaseName"),
//   		TableName: jsii.String("tableName"),
//   		WorkGroup: jsii.String("workGroup"),
//
//   		// the properties below are optional
//   		CatalogName: jsii.String("catalogName"),
//   		OutputLocation: jsii.String("outputLocation"),
//   		Region: jsii.String("region"),
//   	},
//   	Databricks: &DatabricksTableReferenceProperty{
//   		ConnectionType: &DatabricksConnectionTypeProperty{
//   			DeltaSharing: &DatabricksDeltaSharingConnectionProperty{
//   				DeltaShareEndpoint: jsii.String("deltaShareEndpoint"),
//   				ShareName: jsii.String("shareName"),
//   			},
//   		},
//   		SchemaName: jsii.String("schemaName"),
//   		TableName: jsii.String("tableName"),
//   		WorkspaceUrl: jsii.String("workspaceUrl"),
//   	},
//   	Glue: &GlueTableReferenceProperty{
//   		DatabaseName: jsii.String("databaseName"),
//   		TableName: jsii.String("tableName"),
//
//   		// the properties below are optional
//   		Region: jsii.String("region"),
//   	},
//   	Snowflake: &SnowflakeTableReferenceProperty{
//   		AccountIdentifier: jsii.String("accountIdentifier"),
//   		DatabaseName: jsii.String("databaseName"),
//   		SchemaName: jsii.String("schemaName"),
//   		SecretArn: jsii.String("secretArn"),
//   		TableName: jsii.String("tableName"),
//   		TableSchema: &SnowflakeTableSchemaProperty{
//   			V1: &[]interface{}{
//   				&SnowflakeTableSchemaV1Property{
//   					ColumnName: jsii.String("columnName"),
//   					ColumnType: jsii.String("columnType"),
//   				},
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cleanrooms-configuredtable-tablereference.html
//
type CfnConfiguredTable_TableReferenceProperty struct {
	// If present, a reference to the Athena table referred to by this table reference.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cleanrooms-configuredtable-tablereference.html#cfn-cleanrooms-configuredtable-tablereference-athena
	//
	Athena interface{} `field:"optional" json:"athena" yaml:"athena"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cleanrooms-configuredtable-tablereference.html#cfn-cleanrooms-configuredtable-tablereference-databricks
	//
	Databricks interface{} `field:"optional" json:"databricks" yaml:"databricks"`
	// If present, a reference to the AWS Glue table referred to by this table reference.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cleanrooms-configuredtable-tablereference.html#cfn-cleanrooms-configuredtable-tablereference-glue
	//
	Glue interface{} `field:"optional" json:"glue" yaml:"glue"`
	// If present, a reference to the Snowflake table referred to by this table reference.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cleanrooms-configuredtable-tablereference.html#cfn-cleanrooms-configuredtable-tablereference-snowflake
	//
	Snowflake interface{} `field:"optional" json:"snowflake" yaml:"snowflake"`
}

