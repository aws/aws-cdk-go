package awsquicksight


// Data source credentials.
//
// This is a variant type structure. For this structure to be valid, only one of the attributes can be non-null.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const dataSourceCredentialsProperty: quicksight.CfnDataSourcePropsMixin.DataSourceCredentialsProperty = {
//     copySourceArn: 'copySourceArn',
//     credentialPair: {
//       alternateDataSourceParameters: [{
//         amazonElasticsearchParameters: {
//           domain: 'domain',
//         },
//         amazonOpenSearchParameters: {
//           domain: 'domain',
//         },
//         athenaParameters: {
//           consumerAccountRoleArn: 'consumerAccountRoleArn',
//           identityCenterConfiguration: {
//             enableIdentityPropagation: false,
//           },
//           roleArn: 'roleArn',
//           workGroup: 'workGroup',
//         },
//         auroraParameters: {
//           database: 'database',
//           host: 'host',
//           port: 123,
//         },
//         auroraPostgreSqlParameters: {
//           database: 'database',
//           host: 'host',
//           port: 123,
//         },
//         databricksParameters: {
//           authenticationType: 'authenticationType',
//           host: 'host',
//           oAuthParameters: {
//             identityProviderResourceUri: 'identityProviderResourceUri',
//             identityProviderVpcConnectionProperties: {
//               vpcConnectionArn: 'vpcConnectionArn',
//             },
//             oAuthScope: 'oAuthScope',
//             tokenProviderUrl: 'tokenProviderUrl',
//           },
//           port: 123,
//           sqlEndpointPath: 'sqlEndpointPath',
//         },
//         mariaDbParameters: {
//           database: 'database',
//           host: 'host',
//           port: 123,
//         },
//         mySqlParameters: {
//           database: 'database',
//           host: 'host',
//           port: 123,
//         },
//         oracleParameters: {
//           database: 'database',
//           host: 'host',
//           port: 123,
//           useServiceName: false,
//         },
//         postgreSqlParameters: {
//           database: 'database',
//           host: 'host',
//           port: 123,
//         },
//         prestoParameters: {
//           catalog: 'catalog',
//           host: 'host',
//           port: 123,
//         },
//         rdsParameters: {
//           database: 'database',
//           instanceId: 'instanceId',
//         },
//         redshiftParameters: {
//           clusterId: 'clusterId',
//           database: 'database',
//           host: 'host',
//           iamParameters: {
//             autoCreateDatabaseUser: false,
//             databaseGroups: ['databaseGroups'],
//             databaseUser: 'databaseUser',
//             roleArn: 'roleArn',
//           },
//           identityCenterConfiguration: {
//             enableIdentityPropagation: false,
//           },
//           port: 123,
//         },
//         s3Parameters: {
//           manifestFileLocation: {
//             bucket: 'bucket',
//             key: 'key',
//           },
//           roleArn: 'roleArn',
//         },
//         s3TablesParameters: {
//           tableBucketArn: 'tableBucketArn',
//         },
//         snowflakeParameters: {
//           authenticationType: 'authenticationType',
//           database: 'database',
//           databaseAccessControlRole: 'databaseAccessControlRole',
//           host: 'host',
//           oAuthParameters: {
//             identityProviderResourceUri: 'identityProviderResourceUri',
//             identityProviderVpcConnectionProperties: {
//               vpcConnectionArn: 'vpcConnectionArn',
//             },
//             oAuthScope: 'oAuthScope',
//             tokenProviderUrl: 'tokenProviderUrl',
//           },
//           warehouse: 'warehouse',
//         },
//         sparkParameters: {
//           host: 'host',
//           port: 123,
//         },
//         sqlServerParameters: {
//           database: 'database',
//           host: 'host',
//           port: 123,
//         },
//         starburstParameters: {
//           authenticationType: 'authenticationType',
//           catalog: 'catalog',
//           databaseAccessControlRole: 'databaseAccessControlRole',
//           host: 'host',
//           oAuthParameters: {
//             identityProviderResourceUri: 'identityProviderResourceUri',
//             identityProviderVpcConnectionProperties: {
//               vpcConnectionArn: 'vpcConnectionArn',
//             },
//             oAuthScope: 'oAuthScope',
//             tokenProviderUrl: 'tokenProviderUrl',
//           },
//           port: 123,
//           productType: 'productType',
//         },
//         teradataParameters: {
//           database: 'database',
//           host: 'host',
//           port: 123,
//         },
//         trinoParameters: {
//           catalog: 'catalog',
//           host: 'host',
//           port: 123,
//         },
//       }],
//       password: 'password',
//       username: 'username',
//     },
//     keyPairCredentials: {
//       keyPairUsername: 'keyPairUsername',
//       privateKey: 'privateKey',
//       privateKeyPassphrase: 'privateKeyPassphrase',
//     },
//     oAuthClientCredentials: {
//       clientId: 'clientId',
//       clientSecret: 'clientSecret',
//       username: 'username',
//     },
//     secretArn: 'secretArn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourcecredentials.html
//
type CfnDataSourcePropsMixin_DataSourceCredentialsProperty struct {
	// The Amazon Resource Name (ARN) of a data source that has the credential pair that you want to use.
	//
	// When `CopySourceArn` is not null, the credential pair from the data source in the ARN is used as the credentials for the `DataSourceCredentials` structure.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourcecredentials.html#cfn-quicksight-datasource-datasourcecredentials-copysourcearn
	//
	CopySourceArn *string `field:"optional" json:"copySourceArn" yaml:"copySourceArn"`
	// Credential pair.
	//
	// For more information, see `[CredentialPair](https://docs.aws.amazon.com/quicksight/latest/APIReference/API_CredentialPair.html)` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourcecredentials.html#cfn-quicksight-datasource-datasourcecredentials-credentialpair
	//
	CredentialPair interface{} `field:"optional" json:"credentialPair" yaml:"credentialPair"`
	// The credentials for connecting using key-pair.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourcecredentials.html#cfn-quicksight-datasource-datasourcecredentials-keypaircredentials
	//
	KeyPairCredentials interface{} `field:"optional" json:"keyPairCredentials" yaml:"keyPairCredentials"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourcecredentials.html#cfn-quicksight-datasource-datasourcecredentials-oauthclientcredentials
	//
	OAuthClientCredentials interface{} `field:"optional" json:"oAuthClientCredentials" yaml:"oAuthClientCredentials"`
	// The Amazon Resource Name (ARN) of the secret associated with the data source in AWS Secrets Manager .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-datasourcecredentials.html#cfn-quicksight-datasource-datasourcecredentials-secretarn
	//
	SecretArn *string `field:"optional" json:"secretArn" yaml:"secretArn"`
}

