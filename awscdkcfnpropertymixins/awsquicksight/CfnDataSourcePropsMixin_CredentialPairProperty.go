package awsquicksight


// The combination of user name and password that are used as credentials.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const credentialPairProperty: quicksight.CfnDataSourcePropsMixin.CredentialPairProperty = {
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
//     password: 'password',
//     username: 'username',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-credentialpair.html
//
type CfnDataSourcePropsMixin_CredentialPairProperty struct {
	// A set of alternate data source parameters that you want to share for these credentials.
	//
	// The credentials are applied in tandem with the data source parameters when you copy a data source by using a create or update request. The API operation compares the `DataSourceParameters` structure that's in the request with the structures in the `AlternateDataSourceParameters` allow list. If the structures are an exact match, the request is allowed to use the new data source with the existing credentials. If the `AlternateDataSourceParameters` list is null, the `DataSourceParameters` originally used with these `Credentials` is automatically allowed.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-credentialpair.html#cfn-quicksight-datasource-credentialpair-alternatedatasourceparameters
	//
	AlternateDataSourceParameters interface{} `field:"optional" json:"alternateDataSourceParameters" yaml:"alternateDataSourceParameters"`
	// Password.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-credentialpair.html#cfn-quicksight-datasource-credentialpair-password
	//
	Password *string `field:"optional" json:"password" yaml:"password"`
	// User name.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-credentialpair.html#cfn-quicksight-datasource-credentialpair-username
	//
	Username *string `field:"optional" json:"username" yaml:"username"`
}

