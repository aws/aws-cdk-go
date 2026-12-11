package awsamplifygen3


// The resource the integration targets.
//
// Specify exactly one member, matching IntegrationTypeId.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   resourceConfigurationProperty := &ResourceConfigurationProperty{
//   	Bedrock: &BedrockConfigurationProperty{
//   		RegionName: jsii.String("regionName"),
//
//   		// the properties below are optional
//   		ModelId: jsii.String("modelId"),
//   	},
//   	Custom: &CustomConfigurationProperty{
//   		ResourceArn: jsii.String("resourceArn"),
//   	},
//   	Dsql: &DsqlConfigurationProperty{
//   		ClusterArn: jsii.String("clusterArn"),
//   		DatabaseUser: jsii.String("databaseUser"),
//   	},
//   	S3: &S3ConfigurationProperty{
//   		BucketArn: jsii.String("bucketArn"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-resourceconfiguration.html
//
type CfnIntegrationConfiguration_ResourceConfigurationProperty struct {
	// An Amazon Bedrock model integration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-resourceconfiguration.html#cfn-amplifygen3-integrationconfiguration-resourceconfiguration-bedrock
	//
	Bedrock interface{} `field:"optional" json:"bedrock" yaml:"bedrock"`
	// A custom resource integration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-resourceconfiguration.html#cfn-amplifygen3-integrationconfiguration-resourceconfiguration-custom
	//
	Custom interface{} `field:"optional" json:"custom" yaml:"custom"`
	// An Amazon Aurora DSQL cluster integration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-resourceconfiguration.html#cfn-amplifygen3-integrationconfiguration-resourceconfiguration-dsql
	//
	Dsql interface{} `field:"optional" json:"dsql" yaml:"dsql"`
	// An Amazon S3 bucket integration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-resourceconfiguration.html#cfn-amplifygen3-integrationconfiguration-resourceconfiguration-s3
	//
	S3 interface{} `field:"optional" json:"s3" yaml:"s3"`
}

