package awsquicksight

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsquicksight/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a data source.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnDataSourcePropsMixin = new quicksight.CfnDataSourcePropsMixin({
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
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-datasource.html
//
type CfnDataSourcePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnDataSourceMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnDataSourcePropsMixin
type jsiiProxy_CfnDataSourcePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnDataSourcePropsMixin) Props() *CfnDataSourceMixinProps {
	var returns *CfnDataSourceMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnDataSourcePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::QuickSight::DataSource`.
func NewCfnDataSourcePropsMixin(props *CfnDataSourceMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnDataSourcePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnDataSourcePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnDataSourcePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_quicksight.CfnDataSourcePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::QuickSight::DataSource`.
func NewCfnDataSourcePropsMixin_Override(c CfnDataSourcePropsMixin, props *CfnDataSourceMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_quicksight.CfnDataSourcePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnDataSourcePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnDataSourcePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_quicksight.CfnDataSourcePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnDataSourcePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_quicksight.CfnDataSourcePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnDataSourcePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnDataSourcePropsMixin) Supports(construct constructs.IConstruct) *bool {
	if err := c.validateSupportsParameters(construct); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		c,
		"supports",
		[]interface{}{construct},
		&returns,
	)

	return returns
}

