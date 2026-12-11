package awsamplifygen3

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnEnvironment`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var auth interface{}
//
//   cfnEnvironmentProps := &CfnEnvironmentProps{
//   	AppName: jsii.String("appName"),
//   	EnvironmentName: jsii.String("environmentName"),
//   	EnvironmentRoleArn: jsii.String("environmentRoleArn"),
//
//   	// the properties below are optional
//   	Backend: &EnvironmentBackendProperty{
//   		Auth: auth,
//   		Database: &DatabaseConfigProperty{
//   			BackupRetentionDays: jsii.Number(123),
//   			MaxBackendCapacityUnits: jsii.Number(123),
//   		},
//   		DatabaseLogConfig: &DatabaseLogConfigProperty{
//   			CloudWatchLogsConfig: &DatabaseCloudWatchLogsConfigProperty{
//   				Status: jsii.String("status"),
//
//   				// the properties below are optional
//   				LogGroupArn: jsii.String("logGroupArn"),
//   				SamplingRate: jsii.Number(123),
//   			},
//   			S3Config: &DatabaseS3ConfigProperty{
//   				Status: jsii.String("status"),
//
//   				// the properties below are optional
//   				BucketArn: jsii.String("bucketArn"),
//   				SamplingRate: jsii.Number(123),
//   			},
//   		},
//   	},
//   	EnvironmentRolePermissionMode: jsii.String("environmentRolePermissionMode"),
//   	EnvironmentVariables: &[]interface{}{
//   		&EnvironmentVariableProperty{
//   			Key: jsii.String("key"),
//   			Type: jsii.String("type"),
//
//   			// the properties below are optional
//   			Comment: jsii.String("comment"),
//   			Scope: jsii.String("scope"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	GradualRolloutConfig: &GradualRolloutConfigProperty{
//   		PresetConfig: &PresetConfigProperty{
//   			Preset: jsii.String("preset"),
//   		},
//   	},
//   	NetworkConfig: &NetworkConfigProperty{
//   		BuildNetworkConnectorArn: jsii.String("buildNetworkConnectorArn"),
//   		ComputeNetworkConnectorArn: jsii.String("computeNetworkConnectorArn"),
//   	},
//   	SourceConfig: &EnvironmentSourceConfigProperty{
//   		GitSource: &GitSourceProperty{
//   			BranchMatchPatterns: &[]*string{
//   				jsii.String("branchMatchPatterns"),
//   			},
//
//   			// the properties below are optional
//   			DeploymentTriggerEvents: &[]*string{
//   				jsii.String("deploymentTriggerEvents"),
//   			},
//   		},
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	WafLogConfigs: &[]interface{}{
//   		&WafLogConfigProperty{
//   			CloudWatchLogsConfig: &WafCloudWatchLogsConfigProperty{
//   				Status: jsii.String("status"),
//
//   				// the properties below are optional
//   				LogGroupArn: jsii.String("logGroupArn"),
//   				SamplingRate: jsii.Number(123),
//   				Scope: jsii.String("scope"),
//   			},
//   			S3Config: &WafS3ConfigProperty{
//   				Status: jsii.String("status"),
//
//   				// the properties below are optional
//   				BucketArn: jsii.String("bucketArn"),
//   				SamplingRate: jsii.Number(123),
//   				Scope: jsii.String("scope"),
//   			},
//   		},
//   	},
//   	Web: &EnvironmentWebProperty{
//   		AccessLogConfig: &AccessLogConfigProperty{
//   			CloudWatchLogsConfig: &AccessLogCloudWatchLogsConfigProperty{
//   				Status: jsii.String("status"),
//
//   				// the properties below are optional
//   				LogGroupArn: jsii.String("logGroupArn"),
//   				SamplingRate: jsii.Number(123),
//   			},
//   			S3Config: &AccessLogS3ConfigProperty{
//   				Status: jsii.String("status"),
//
//   				// the properties below are optional
//   				BucketArn: jsii.String("bucketArn"),
//   				SamplingRate: jsii.Number(123),
//   			},
//   		},
//   		EnvironmentAliasConfig: &EnvironmentAliasConfigProperty{
//   			RoutingMode: jsii.String("routingMode"),
//   		},
//   		SkewProtectionConfig: &SkewProtectionConfigProperty{
//   			CookieMaxAgeSeconds: jsii.Number(123),
//   			Status: jsii.String("status"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-environment.html
//
type CfnEnvironmentProps struct {
	// The name of the app the environment belongs to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-environment.html#cfn-amplifygen3-environment-appname
	//
	AppName *string `field:"required" json:"appName" yaml:"appName"`
	// The name of the environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-environment.html#cfn-amplifygen3-environment-environmentname
	//
	EnvironmentName *string `field:"required" json:"environmentName" yaml:"environmentName"`
	// The ARN of the IAM role that the environment's compute assumes.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-environment.html#cfn-amplifygen3-environment-environmentrolearn
	//
	EnvironmentRoleArn *string `field:"required" json:"environmentRoleArn" yaml:"environmentRoleArn"`
	// Backend settings for the environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-environment.html#cfn-amplifygen3-environment-backend
	//
	Backend interface{} `field:"optional" json:"backend" yaml:"backend"`
	// SCOPED limits the role with session policies;
	//
	// FULL assumes it with its full permissions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-environment.html#cfn-amplifygen3-environment-environmentrolepermissionmode
	//
	EnvironmentRolePermissionMode *string `field:"optional" json:"environmentRolePermissionMode" yaml:"environmentRolePermissionMode"`
	// Environment variables for the environment.
	//
	// Changes take effect on the next deployment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-environment.html#cfn-amplifygen3-environment-environmentvariables
	//
	EnvironmentVariables interface{} `field:"optional" json:"environmentVariables" yaml:"environmentVariables"`
	// How deployments roll out to the environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-environment.html#cfn-amplifygen3-environment-gradualrolloutconfig
	//
	GradualRolloutConfig interface{} `field:"optional" json:"gradualRolloutConfig" yaml:"gradualRolloutConfig"`
	// The network connectors that the environment's build and runtime compute use.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-environment.html#cfn-amplifygen3-environment-networkconfig
	//
	NetworkConfig interface{} `field:"optional" json:"networkConfig" yaml:"networkConfig"`
	// The source configuration of the environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-environment.html#cfn-amplifygen3-environment-sourceconfig
	//
	SourceConfig interface{} `field:"optional" json:"sourceConfig" yaml:"sourceConfig"`
	// Tags to apply to the resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-environment.html#cfn-amplifygen3-environment-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// WAF log delivery settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-environment.html#cfn-amplifygen3-environment-waflogconfigs
	//
	WafLogConfigs interface{} `field:"optional" json:"wafLogConfigs" yaml:"wafLogConfigs"`
	// Web hosting settings for the environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-environment.html#cfn-amplifygen3-environment-web
	//
	Web interface{} `field:"optional" json:"web" yaml:"web"`
}

