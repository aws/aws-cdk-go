package awsquicksight


// The parameters that Quick Sight uses to connect to your underlying data source.
//
// This is a variant type structure. For this structure to be valid, only one of the attributes can be non-null.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const dataSourceParametersProperty: quicksight.CfnDataSourcePropsMixin.DataSourceParametersProperty = {
//     amazonElasticsearchParameters: {
//       domain: 'domain',
//     },
//     amazonOpenSearchParameters: {
//       domain: 'domain',
//     },
//     athenaParameters: {
//       consumerAccountRoleArn: 'consumerAccountRoleArn',
//       identityCenterConfiguration: {
//         enableIdentityPropagation: false,
//       },
//       roleArn: 'roleArn',
//       workGroup: 'workGroup',
//     },
//     auroraParameters: {
//       database: 'database',
//       host: 'host',
//       port: 123,
//     },
//     auroraPostgreSqlParameters: {
//       database: 'database',
//       host: 'host',
//       port: 123,
//     },
//     databricksParameters: {
//       authenticationType: 'authenticationType',
//       host: 'host',
//       oAuthParameters: {
//         identityProviderResourceUri: 'identityProviderResourceUri',
//         identityProviderVpcConnectionProperties: {
//           vpcConnectionArn: 'vpcConnectionArn',
//         },
//         oAuthScope: 'oAuthScope',
//         tokenProviderUrl: 'tokenProviderUrl',
//       },
//       port: 123,
//       sqlEndpointPath: 'sqlEndpointPath',
//     },
//     mariaDbParameters: {
//       database: 'database',
//       host: 'host',
//       port: 123,
//     },
//     mySqlParameters: {
//       database: 'database',
//       host: 'host',
//       port: 123,
//     },
//     oracleParameters: {
//       database: 'database',
//       host: 'host',
//       port: 123,
//       useServiceName: false,
//     },
//     postgreSqlParameters: {
//       database: 'database',
//       host: 'host',
//       port: 123,
//     },
//     prestoParameters: {
//       catalog: 'catalog',
//       host: 'host',
//       port: 123,
//     },
//     rdsParameters: {
//       database: 'database',
//       instanceId: 'instanceId',
//     },
//     redshiftParameters: {
//       clusterId: 'clusterId',
//       database: 'database',
//       host: 'host',
//       iamParameters: {
//         autoCreateDatabaseUser: false,
//         databaseGroups: ['databaseGroups'],
//         databaseUser: 'databaseUser',
//         roleArn: 'roleArn',
//       },
//       identityCenterConfiguration: {
//         enableIdentityPropagation: false,
//       },
//       port: 123,
//     },
//     s3Parameters: {
//       manifestFileLocation: {
//         bucket: 'bucket',
//         key: 'key',
//       },
//       roleArn: 'roleArn',
//     },
//     s3TablesParameters: {
//       tableBucketArn: 'tableBucketArn',
//     },
//     snowflakeParameters: {
//       authenticationType: 'authenticationType',
//       database: 'database',
//       databaseAccessControlRole: 'databaseAccessControlRole',
//       host: 'host',
//       oAuthParameters: {
//         identityProviderResourceUri: 'identityProviderResourceUri',
//         identityProviderVpcConnectionProperties: {
//           vpcConnectionArn: 'vpcConnectionArn',
//         },
//         oAuthScope: 'oAuthScope',
//         tokenProviderUrl: 'tokenProviderUrl',
//       },
//       warehouse: 'warehouse',
//     },
//     sparkParameters: {
//       host: 'host',
//       port: 123,
//     },
//     sqlServerParameters: {
//       database: 'database',
//       host: 'host',
//       port: 123,
//     },
//     starburstParameters: {
//       authenticationType: 'authenticationType',
//       catalog: 'catalog',
//       databaseAccessControlRole: 'databaseAccessControlRole',
//       host: 'host',
//       oAuthParameters: {
//         identityProviderResourceUri: 'identityProviderResourceUri',
//         identityProviderVpcConnectionProperties: {
//           vpcConnectionArn: 'vpcConnectionArn',
//         },
//         oAuthScope: 'oAuthScope',
//         tokenProviderUrl: 'tokenProviderUrl',
//       },
//       port: 123,
//       productType: 'productType',
//     },
//     teradataParameters: {
//       database: 'database',
//       host: 'host',
//       port: 123,
//     },
//     trinoParameters: {
//       catalog: 'catalog',
//       host: 'host',
//       port: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html
//
type CfnDataSourcePropsMixin_DataSourceParametersProperty struct {
	// The parameters for OpenSearch.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-amazonelasticsearchparameters
	//
	AmazonElasticsearchParameters interface{} `field:"optional" json:"amazonElasticsearchParameters" yaml:"amazonElasticsearchParameters"`
	// The parameters for OpenSearch.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-amazonopensearchparameters
	//
	AmazonOpenSearchParameters interface{} `field:"optional" json:"amazonOpenSearchParameters" yaml:"amazonOpenSearchParameters"`
	// The parameters for Amazon Athena.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-athenaparameters
	//
	AthenaParameters interface{} `field:"optional" json:"athenaParameters" yaml:"athenaParameters"`
	// The parameters for Amazon Aurora MySQL.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-auroraparameters
	//
	AuroraParameters interface{} `field:"optional" json:"auroraParameters" yaml:"auroraParameters"`
	// The parameters for Amazon Aurora.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-aurorapostgresqlparameters
	//
	AuroraPostgreSqlParameters interface{} `field:"optional" json:"auroraPostgreSqlParameters" yaml:"auroraPostgreSqlParameters"`
	// The required parameters that are needed to connect to a Databricks data source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-databricksparameters
	//
	DatabricksParameters interface{} `field:"optional" json:"databricksParameters" yaml:"databricksParameters"`
	// The parameters for MariaDB.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-mariadbparameters
	//
	MariaDbParameters interface{} `field:"optional" json:"mariaDbParameters" yaml:"mariaDbParameters"`
	// The parameters for MySQL.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-mysqlparameters
	//
	MySqlParameters interface{} `field:"optional" json:"mySqlParameters" yaml:"mySqlParameters"`
	// Oracle parameters.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-oracleparameters
	//
	OracleParameters interface{} `field:"optional" json:"oracleParameters" yaml:"oracleParameters"`
	// The parameters for PostgreSQL.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-postgresqlparameters
	//
	PostgreSqlParameters interface{} `field:"optional" json:"postgreSqlParameters" yaml:"postgreSqlParameters"`
	// The parameters for Presto.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-prestoparameters
	//
	PrestoParameters interface{} `field:"optional" json:"prestoParameters" yaml:"prestoParameters"`
	// The parameters for Amazon RDS.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-rdsparameters
	//
	RdsParameters interface{} `field:"optional" json:"rdsParameters" yaml:"rdsParameters"`
	// The parameters for Amazon Redshift.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-redshiftparameters
	//
	RedshiftParameters interface{} `field:"optional" json:"redshiftParameters" yaml:"redshiftParameters"`
	// The parameters for S3.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-s3parameters
	//
	S3Parameters interface{} `field:"optional" json:"s3Parameters" yaml:"s3Parameters"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-s3tablesparameters
	//
	S3TablesParameters interface{} `field:"optional" json:"s3TablesParameters" yaml:"s3TablesParameters"`
	// The parameters for Snowflake.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-snowflakeparameters
	//
	SnowflakeParameters interface{} `field:"optional" json:"snowflakeParameters" yaml:"snowflakeParameters"`
	// The parameters for Spark.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-sparkparameters
	//
	SparkParameters interface{} `field:"optional" json:"sparkParameters" yaml:"sparkParameters"`
	// The parameters for SQL Server.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-sqlserverparameters
	//
	SqlServerParameters interface{} `field:"optional" json:"sqlServerParameters" yaml:"sqlServerParameters"`
	// The parameters that are required to connect to a Starburst data source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-starburstparameters
	//
	StarburstParameters interface{} `field:"optional" json:"starburstParameters" yaml:"starburstParameters"`
	// The parameters for Teradata.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-teradataparameters
	//
	TeradataParameters interface{} `field:"optional" json:"teradataParameters" yaml:"teradataParameters"`
	// The parameters that are required to connect to a Trino data source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourceparameters.html#cfn-quicksight-datasource-datasourceparameters-trinoparameters
	//
	TrinoParameters interface{} `field:"optional" json:"trinoParameters" yaml:"trinoParameters"`
}

