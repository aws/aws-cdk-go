package awsamplifygen3

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnIntegrationConfiguration`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnIntegrationConfigurationProps := &CfnIntegrationConfigurationProps{
//   	IntegrationName: jsii.String("integrationName"),
//   	IntegrationTypeId: jsii.String("integrationTypeId"),
//
//   	// the properties below are optional
//   	EnvironmentVariables: &[]interface{}{
//   		&EnvironmentVariableProperty{
//   			Key: jsii.String("key"),
//
//   			// the properties below are optional
//   			KeyOverride: jsii.String("keyOverride"),
//   			Type: jsii.String("type"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	ResourceConfiguration: &ResourceConfigurationProperty{
//   		Bedrock: &BedrockConfigurationProperty{
//   			RegionName: jsii.String("regionName"),
//
//   			// the properties below are optional
//   			ModelId: jsii.String("modelId"),
//   		},
//   		Custom: &CustomConfigurationProperty{
//   			ResourceArn: jsii.String("resourceArn"),
//   		},
//   		Dsql: &DsqlConfigurationProperty{
//   			ClusterArn: jsii.String("clusterArn"),
//   			DatabaseUser: jsii.String("databaseUser"),
//   		},
//   		S3: &S3ConfigurationProperty{
//   			BucketArn: jsii.String("bucketArn"),
//   		},
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-integrationconfiguration.html
//
type CfnIntegrationConfigurationProps struct {
	// The name of the integration configuration.
	//
	// The name must be unique within the account and Region.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-integrationconfiguration.html#cfn-amplifygen3-integrationconfiguration-integrationname
	//
	IntegrationName *string `field:"required" json:"integrationName" yaml:"integrationName"`
	// The integration type, from the catalog that ListIntegrationTypes returns: aws:s3:bucket, aws:dsql:cluster, aws:bedrock:model or custom.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-integrationconfiguration.html#cfn-amplifygen3-integrationconfiguration-integrationtypeid
	//
	IntegrationTypeId *string `field:"required" json:"integrationTypeId" yaml:"integrationTypeId"`
	// The environment variables the integration provides to connected apps.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-integrationconfiguration.html#cfn-amplifygen3-integrationconfiguration-environmentvariables
	//
	EnvironmentVariables interface{} `field:"optional" json:"environmentVariables" yaml:"environmentVariables"`
	// The resource the integration targets.
	//
	// Specify exactly one member, matching IntegrationTypeId.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-integrationconfiguration.html#cfn-amplifygen3-integrationconfiguration-resourceconfiguration
	//
	ResourceConfiguration interface{} `field:"optional" json:"resourceConfiguration" yaml:"resourceConfiguration"`
	// The tags to apply to the integration configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-integrationconfiguration.html#cfn-amplifygen3-integrationconfiguration-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

