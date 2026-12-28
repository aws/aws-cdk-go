package awsquicksight


// The parameters for Snowflake.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const snowflakeParametersProperty: quicksight.CfnDataSourcePropsMixin.SnowflakeParametersProperty = {
//     authenticationType: 'authenticationType',
//     database: 'database',
//     databaseAccessControlRole: 'databaseAccessControlRole',
//     host: 'host',
//     oAuthParameters: {
//       identityProviderResourceUri: 'identityProviderResourceUri',
//       identityProviderVpcConnectionProperties: {
//         vpcConnectionArn: 'vpcConnectionArn',
//       },
//       oAuthScope: 'oAuthScope',
//       tokenProviderUrl: 'tokenProviderUrl',
//     },
//     warehouse: 'warehouse',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-snowflakeparameters.html
//
type CfnDataSourcePropsMixin_SnowflakeParametersProperty struct {
	// The authentication type that you want to use for your connection.
	//
	// This parameter accepts OAuth and non-OAuth authentication types.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-snowflakeparameters.html#cfn-quicksight-datasource-snowflakeparameters-authenticationtype
	//
	AuthenticationType *string `field:"optional" json:"authenticationType" yaml:"authenticationType"`
	// Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-snowflakeparameters.html#cfn-quicksight-datasource-snowflakeparameters-database
	//
	Database *string `field:"optional" json:"database" yaml:"database"`
	// The database access control role.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-snowflakeparameters.html#cfn-quicksight-datasource-snowflakeparameters-databaseaccesscontrolrole
	//
	DatabaseAccessControlRole *string `field:"optional" json:"databaseAccessControlRole" yaml:"databaseAccessControlRole"`
	// Host.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-snowflakeparameters.html#cfn-quicksight-datasource-snowflakeparameters-host
	//
	Host *string `field:"optional" json:"host" yaml:"host"`
	// An object that contains information needed to create a data source connection between an Quick Sight account and Snowflake.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-snowflakeparameters.html#cfn-quicksight-datasource-snowflakeparameters-oauthparameters
	//
	OAuthParameters interface{} `field:"optional" json:"oAuthParameters" yaml:"oAuthParameters"`
	// Warehouse.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-snowflakeparameters.html#cfn-quicksight-datasource-snowflakeparameters-warehouse
	//
	Warehouse *string `field:"optional" json:"warehouse" yaml:"warehouse"`
}

