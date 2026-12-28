package awsquicksight

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnDataSourcePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const cfnDataSourceMixinProps: quicksight.CfnDataSourceMixinProps = {
//     alternateDataSourceParameters: [{
//       amazonElasticsearchParameters: {
//         domain: 'domain',
//       },
//       amazonOpenSearchParameters: {
//         domain: 'domain',
//       },
//       athenaParameters: {
//         consumerAccountRoleArn: 'consumerAccountRoleArn',
//         identityCenterConfiguration: {
//           enableIdentityPropagation: false,
//         },
//         roleArn: 'roleArn',
//         workGroup: 'workGroup',
//       },
//       auroraParameters: {
//         database: 'database',
//         host: 'host',
//         port: 123,
//       },
//       auroraPostgreSqlParameters: {
//         database: 'database',
//         host: 'host',
//         port: 123,
//       },
//       databricksParameters: {
//         authenticationType: 'authenticationType',
//         host: 'host',
//         oAuthParameters: {
//           identityProviderResourceUri: 'identityProviderResourceUri',
//           identityProviderVpcConnectionProperties: {
//             vpcConnectionArn: 'vpcConnectionArn',
//           },
//           oAuthScope: 'oAuthScope',
//           tokenProviderUrl: 'tokenProviderUrl',
//         },
//         port: 123,
//         sqlEndpointPath: 'sqlEndpointPath',
//       },
//       mariaDbParameters: {
//         database: 'database',
//         host: 'host',
//         port: 123,
//       },
//       mySqlParameters: {
//         database: 'database',
//         host: 'host',
//         port: 123,
//       },
//       oracleParameters: {
//         database: 'database',
//         host: 'host',
//         port: 123,
//         useServiceName: false,
//       },
//       postgreSqlParameters: {
//         database: 'database',
//         host: 'host',
//         port: 123,
//       },
//       prestoParameters: {
//         catalog: 'catalog',
//         host: 'host',
//         port: 123,
//       },
//       rdsParameters: {
//         database: 'database',
//         instanceId: 'instanceId',
//       },
//       redshiftParameters: {
//         clusterId: 'clusterId',
//         database: 'database',
//         host: 'host',
//         iamParameters: {
//           autoCreateDatabaseUser: false,
//           databaseGroups: ['databaseGroups'],
//           databaseUser: 'databaseUser',
//           roleArn: 'roleArn',
//         },
//         identityCenterConfiguration: {
//           enableIdentityPropagation: false,
//         },
//         port: 123,
//       },
//       s3Parameters: {
//         manifestFileLocation: {
//           bucket: 'bucket',
//           key: 'key',
//         },
//         roleArn: 'roleArn',
//       },
//       s3TablesParameters: {
//         tableBucketArn: 'tableBucketArn',
//       },
//       snowflakeParameters: {
//         authenticationType: 'authenticationType',
//         database: 'database',
//         databaseAccessControlRole: 'databaseAccessControlRole',
//         host: 'host',
//         oAuthParameters: {
//           identityProviderResourceUri: 'identityProviderResourceUri',
//           identityProviderVpcConnectionProperties: {
//             vpcConnectionArn: 'vpcConnectionArn',
//           },
//           oAuthScope: 'oAuthScope',
//           tokenProviderUrl: 'tokenProviderUrl',
//         },
//         warehouse: 'warehouse',
//       },
//       sparkParameters: {
//         host: 'host',
//         port: 123,
//       },
//       sqlServerParameters: {
//         database: 'database',
//         host: 'host',
//         port: 123,
//       },
//       starburstParameters: {
//         authenticationType: 'authenticationType',
//         catalog: 'catalog',
//         databaseAccessControlRole: 'databaseAccessControlRole',
//         host: 'host',
//         oAuthParameters: {
//           identityProviderResourceUri: 'identityProviderResourceUri',
//           identityProviderVpcConnectionProperties: {
//             vpcConnectionArn: 'vpcConnectionArn',
//           },
//           oAuthScope: 'oAuthScope',
//           tokenProviderUrl: 'tokenProviderUrl',
//         },
//         port: 123,
//         productType: 'productType',
//       },
//       teradataParameters: {
//         database: 'database',
//         host: 'host',
//         port: 123,
//       },
//       trinoParameters: {
//         catalog: 'catalog',
//         host: 'host',
//         port: 123,
//       },
//     }],
//     awsAccountId: 'awsAccountId',
//     credentials: {
//       copySourceArn: 'copySourceArn',
//       credentialPair: {
//         alternateDataSourceParameters: [{
//           amazonElasticsearchParameters: {
//             domain: 'domain',
//           },
//           amazonOpenSearchParameters: {
//             domain: 'domain',
//           },
//           athenaParameters: {
//             consumerAccountRoleArn: 'consumerAccountRoleArn',
//             identityCenterConfiguration: {
//               enableIdentityPropagation: false,
//             },
//             roleArn: 'roleArn',
//             workGroup: 'workGroup',
//           },
//           auroraParameters: {
//             database: 'database',
//             host: 'host',
//             port: 123,
//           },
//           auroraPostgreSqlParameters: {
//             database: 'database',
//             host: 'host',
//             port: 123,
//           },
//           databricksParameters: {
//             authenticationType: 'authenticationType',
//             host: 'host',
//             oAuthParameters: {
//               identityProviderResourceUri: 'identityProviderResourceUri',
//               identityProviderVpcConnectionProperties: {
//                 vpcConnectionArn: 'vpcConnectionArn',
//               },
//               oAuthScope: 'oAuthScope',
//               tokenProviderUrl: 'tokenProviderUrl',
//             },
//             port: 123,
//             sqlEndpointPath: 'sqlEndpointPath',
//           },
//           mariaDbParameters: {
//             database: 'database',
//             host: 'host',
//             port: 123,
//           },
//           mySqlParameters: {
//             database: 'database',
//             host: 'host',
//             port: 123,
//           },
//           oracleParameters: {
//             database: 'database',
//             host: 'host',
//             port: 123,
//             useServiceName: false,
//           },
//           postgreSqlParameters: {
//             database: 'database',
//             host: 'host',
//             port: 123,
//           },
//           prestoParameters: {
//             catalog: 'catalog',
//             host: 'host',
//             port: 123,
//           },
//           rdsParameters: {
//             database: 'database',
//             instanceId: 'instanceId',
//           },
//           redshiftParameters: {
//             clusterId: 'clusterId',
//             database: 'database',
//             host: 'host',
//             iamParameters: {
//               autoCreateDatabaseUser: false,
//               databaseGroups: ['databaseGroups'],
//               databaseUser: 'databaseUser',
//               roleArn: 'roleArn',
//             },
//             identityCenterConfiguration: {
//               enableIdentityPropagation: false,
//             },
//             port: 123,
//           },
//           s3Parameters: {
//             manifestFileLocation: {
//               bucket: 'bucket',
//               key: 'key',
//             },
//             roleArn: 'roleArn',
//           },
//           s3TablesParameters: {
//             tableBucketArn: 'tableBucketArn',
//           },
//           snowflakeParameters: {
//             authenticationType: 'authenticationType',
//             database: 'database',
//             databaseAccessControlRole: 'databaseAccessControlRole',
//             host: 'host',
//             oAuthParameters: {
//               identityProviderResourceUri: 'identityProviderResourceUri',
//               identityProviderVpcConnectionProperties: {
//                 vpcConnectionArn: 'vpcConnectionArn',
//               },
//               oAuthScope: 'oAuthScope',
//               tokenProviderUrl: 'tokenProviderUrl',
//             },
//             warehouse: 'warehouse',
//           },
//           sparkParameters: {
//             host: 'host',
//             port: 123,
//           },
//           sqlServerParameters: {
//             database: 'database',
//             host: 'host',
//             port: 123,
//           },
//           starburstParameters: {
//             authenticationType: 'authenticationType',
//             catalog: 'catalog',
//             databaseAccessControlRole: 'databaseAccessControlRole',
//             host: 'host',
//             oAuthParameters: {
//               identityProviderResourceUri: 'identityProviderResourceUri',
//               identityProviderVpcConnectionProperties: {
//                 vpcConnectionArn: 'vpcConnectionArn',
//               },
//               oAuthScope: 'oAuthScope',
//               tokenProviderUrl: 'tokenProviderUrl',
//             },
//             port: 123,
//             productType: 'productType',
//           },
//           teradataParameters: {
//             database: 'database',
//             host: 'host',
//             port: 123,
//           },
//           trinoParameters: {
//             catalog: 'catalog',
//             host: 'host',
//             port: 123,
//           },
//         }],
//         password: 'password',
//         username: 'username',
//       },
//       keyPairCredentials: {
//         keyPairUsername: 'keyPairUsername',
//         privateKey: 'privateKey',
//         privateKeyPassphrase: 'privateKeyPassphrase',
//       },
//       oAuthClientCredentials: {
//         clientId: 'clientId',
//         clientSecret: 'clientSecret',
//         username: 'username',
//       },
//       secretArn: 'secretArn',
//     },
//     dataSourceId: 'dataSourceId',
//     dataSourceParameters: {
//       amazonElasticsearchParameters: {
//         domain: 'domain',
//       },
//       amazonOpenSearchParameters: {
//         domain: 'domain',
//       },
//       athenaParameters: {
//         consumerAccountRoleArn: 'consumerAccountRoleArn',
//         identityCenterConfiguration: {
//           enableIdentityPropagation: false,
//         },
//         roleArn: 'roleArn',
//         workGroup: 'workGroup',
//       },
//       auroraParameters: {
//         database: 'database',
//         host: 'host',
//         port: 123,
//       },
//       auroraPostgreSqlParameters: {
//         database: 'database',
//         host: 'host',
//         port: 123,
//       },
//       databricksParameters: {
//         authenticationType: 'authenticationType',
//         host: 'host',
//         oAuthParameters: {
//           identityProviderResourceUri: 'identityProviderResourceUri',
//           identityProviderVpcConnectionProperties: {
//             vpcConnectionArn: 'vpcConnectionArn',
//           },
//           oAuthScope: 'oAuthScope',
//           tokenProviderUrl: 'tokenProviderUrl',
//         },
//         port: 123,
//         sqlEndpointPath: 'sqlEndpointPath',
//       },
//       mariaDbParameters: {
//         database: 'database',
//         host: 'host',
//         port: 123,
//       },
//       mySqlParameters: {
//         database: 'database',
//         host: 'host',
//         port: 123,
//       },
//       oracleParameters: {
//         database: 'database',
//         host: 'host',
//         port: 123,
//         useServiceName: false,
//       },
//       postgreSqlParameters: {
//         database: 'database',
//         host: 'host',
//         port: 123,
//       },
//       prestoParameters: {
//         catalog: 'catalog',
//         host: 'host',
//         port: 123,
//       },
//       rdsParameters: {
//         database: 'database',
//         instanceId: 'instanceId',
//       },
//       redshiftParameters: {
//         clusterId: 'clusterId',
//         database: 'database',
//         host: 'host',
//         iamParameters: {
//           autoCreateDatabaseUser: false,
//           databaseGroups: ['databaseGroups'],
//           databaseUser: 'databaseUser',
//           roleArn: 'roleArn',
//         },
//         identityCenterConfiguration: {
//           enableIdentityPropagation: false,
//         },
//         port: 123,
//       },
//       s3Parameters: {
//         manifestFileLocation: {
//           bucket: 'bucket',
//           key: 'key',
//         },
//         roleArn: 'roleArn',
//       },
//       s3TablesParameters: {
//         tableBucketArn: 'tableBucketArn',
//       },
//       snowflakeParameters: {
//         authenticationType: 'authenticationType',
//         database: 'database',
//         databaseAccessControlRole: 'databaseAccessControlRole',
//         host: 'host',
//         oAuthParameters: {
//           identityProviderResourceUri: 'identityProviderResourceUri',
//           identityProviderVpcConnectionProperties: {
//             vpcConnectionArn: 'vpcConnectionArn',
//           },
//           oAuthScope: 'oAuthScope',
//           tokenProviderUrl: 'tokenProviderUrl',
//         },
//         warehouse: 'warehouse',
//       },
//       sparkParameters: {
//         host: 'host',
//         port: 123,
//       },
//       sqlServerParameters: {
//         database: 'database',
//         host: 'host',
//         port: 123,
//       },
//       starburstParameters: {
//         authenticationType: 'authenticationType',
//         catalog: 'catalog',
//         databaseAccessControlRole: 'databaseAccessControlRole',
//         host: 'host',
//         oAuthParameters: {
//           identityProviderResourceUri: 'identityProviderResourceUri',
//           identityProviderVpcConnectionProperties: {
//             vpcConnectionArn: 'vpcConnectionArn',
//           },
//           oAuthScope: 'oAuthScope',
//           tokenProviderUrl: 'tokenProviderUrl',
//         },
//         port: 123,
//         productType: 'productType',
//       },
//       teradataParameters: {
//         database: 'database',
//         host: 'host',
//         port: 123,
//       },
//       trinoParameters: {
//         catalog: 'catalog',
//         host: 'host',
//         port: 123,
//       },
//     },
//     errorInfo: {
//       message: 'message',
//       type: 'type',
//     },
//     folderArns: ['folderArns'],
//     name: 'name',
//     permissions: [{
//       actions: ['actions'],
//       principal: 'principal',
//       resource: 'resource',
//     }],
//     sslProperties: {
//       disableSsl: false,
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     type: 'type',
//     vpcConnectionProperties: {
//       vpcConnectionArn: 'vpcConnectionArn',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-datasource.html
//
type CfnDataSourceMixinProps struct {
	// A set of alternate data source parameters that you want to share for the credentials stored with this data source.
	//
	// The credentials are applied in tandem with the data source parameters when you copy a data source by using a create or update request. The API operation compares the `DataSourceParameters` structure that's in the request with the structures in the `AlternateDataSourceParameters` allow list. If the structures are an exact match, the request is allowed to use the credentials from this existing data source. If the `AlternateDataSourceParameters` list is null, the `Credentials` originally used with this `DataSourceParameters` are automatically allowed.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-datasource.html#cfn-quicksight-datasource-alternatedatasourceparameters
	//
	AlternateDataSourceParameters interface{} `field:"optional" json:"alternateDataSourceParameters" yaml:"alternateDataSourceParameters"`
	// The AWS account ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-datasource.html#cfn-quicksight-datasource-awsaccountid
	//
	AwsAccountId *string `field:"optional" json:"awsAccountId" yaml:"awsAccountId"`
	// The credentials Amazon Quick Sight that uses to connect to your underlying source.
	//
	// Currently, only credentials based on user name and password are supported.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-datasource.html#cfn-quicksight-datasource-credentials
	//
	Credentials interface{} `field:"optional" json:"credentials" yaml:"credentials"`
	// An ID for the data source.
	//
	// This ID is unique per AWS Region for each AWS account.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-datasource.html#cfn-quicksight-datasource-datasourceid
	//
	DataSourceId *string `field:"optional" json:"dataSourceId" yaml:"dataSourceId"`
	// The parameters that Amazon Quick Sight uses to connect to your underlying source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-datasource.html#cfn-quicksight-datasource-datasourceparameters
	//
	DataSourceParameters interface{} `field:"optional" json:"dataSourceParameters" yaml:"dataSourceParameters"`
	// Error information from the last update or the creation of the data source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-datasource.html#cfn-quicksight-datasource-errorinfo
	//
	ErrorInfo interface{} `field:"optional" json:"errorInfo" yaml:"errorInfo"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-datasource.html#cfn-quicksight-datasource-folderarns
	//
	FolderArns *[]*string `field:"optional" json:"folderArns" yaml:"folderArns"`
	// A display name for the data source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-datasource.html#cfn-quicksight-datasource-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// A list of resource permissions on the data source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-datasource.html#cfn-quicksight-datasource-permissions
	//
	Permissions interface{} `field:"optional" json:"permissions" yaml:"permissions"`
	// Secure Socket Layer (SSL) properties that apply when Amazon Quick Sight connects to your underlying source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-datasource.html#cfn-quicksight-datasource-sslproperties
	//
	SslProperties interface{} `field:"optional" json:"sslProperties" yaml:"sslProperties"`
	// Contains a map of the key-value pairs for the resource tag or tags assigned to the data source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-datasource.html#cfn-quicksight-datasource-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The type of the data source. To return a list of all data sources, use `ListDataSources` .
	//
	// Use `AMAZON_ELASTICSEARCH` for Amazon OpenSearch Service.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-datasource.html#cfn-quicksight-datasource-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
	// Use this parameter only when you want Amazon Quick Sight to use a VPC connection when connecting to your underlying source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-datasource.html#cfn-quicksight-datasource-vpcconnectionproperties
	//
	VpcConnectionProperties interface{} `field:"optional" json:"vpcConnectionProperties" yaml:"vpcConnectionProperties"`
}

