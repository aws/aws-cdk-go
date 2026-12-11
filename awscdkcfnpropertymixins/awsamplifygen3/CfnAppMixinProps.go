package awsamplifygen3

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnAppPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var auth interface{}
//
//   cfnAppMixinProps := &CfnAppMixinProps{
//   	AppName: jsii.String("appName"),
//   	Backend: &AppBackendProperty{
//   		MigrationsDirectory: jsii.String("migrationsDirectory"),
//   	},
//   	PreviewEnvironment: &PrescribedEnvironmentProperty{
//   		Backend: &EnvironmentBackendProperty{
//   			Auth: auth,
//   			Database: &DatabaseConfigProperty{
//   				BackupRetentionDays: jsii.Number(123),
//   				MaxBackendCapacityUnits: jsii.Number(123),
//   			},
//   			DatabaseLogConfig: &DatabaseLogConfigProperty{
//   				CloudWatchLogsConfig: &DatabaseCloudWatchLogsConfigProperty{
//   					LogGroupArn: jsii.String("logGroupArn"),
//   					SamplingRate: jsii.Number(123),
//   					Status: jsii.String("status"),
//   				},
//   				S3Config: &DatabaseS3ConfigProperty{
//   					BucketArn: jsii.String("bucketArn"),
//   					SamplingRate: jsii.Number(123),
//   					Status: jsii.String("status"),
//   				},
//   			},
//   		},
//   		CreatedAt: jsii.String("createdAt"),
//   		EnvironmentArn: jsii.String("environmentArn"),
//   		EnvironmentName: jsii.String("environmentName"),
//   		EnvironmentRoleArn: jsii.String("environmentRoleArn"),
//   		EnvironmentRolePermissionMode: jsii.String("environmentRolePermissionMode"),
//   		EnvironmentVariables: &[]interface{}{
//   			&EnvironmentVariableProperty{
//   				Comment: jsii.String("comment"),
//   				Key: jsii.String("key"),
//   				Scope: jsii.String("scope"),
//   				Type: jsii.String("type"),
//   				Value: jsii.String("value"),
//   			},
//   		},
//   		GradualRolloutConfig: &GradualRolloutConfigProperty{
//   			PresetConfig: &PresetConfigProperty{
//   				Preset: jsii.String("preset"),
//   			},
//   		},
//   		NetworkConfig: &NetworkConfigProperty{
//   			BuildNetworkConnectorArn: jsii.String("buildNetworkConnectorArn"),
//   			ComputeNetworkConnectorArn: jsii.String("computeNetworkConnectorArn"),
//   		},
//   		SourceConfig: &EnvironmentSourceConfigProperty{
//   			GitSource: &GitSourceProperty{
//   				BranchMatchPatterns: &[]*string{
//   					jsii.String("branchMatchPatterns"),
//   				},
//   				DeploymentTriggerEvents: &[]*string{
//   					jsii.String("deploymentTriggerEvents"),
//   				},
//   			},
//   		},
//   		WafLogConfigs: &[]interface{}{
//   			&WafLogConfigProperty{
//   				CloudWatchLogsConfig: &WafCloudWatchLogsConfigProperty{
//   					LogGroupArn: jsii.String("logGroupArn"),
//   					SamplingRate: jsii.Number(123),
//   					Scope: jsii.String("scope"),
//   					Status: jsii.String("status"),
//   				},
//   				S3Config: &WafS3ConfigProperty{
//   					BucketArn: jsii.String("bucketArn"),
//   					SamplingRate: jsii.Number(123),
//   					Scope: jsii.String("scope"),
//   					Status: jsii.String("status"),
//   				},
//   			},
//   		},
//   		Web: &EnvironmentWebProperty{
//   			AccessLogConfig: &AccessLogConfigProperty{
//   				CloudWatchLogsConfig: &AccessLogCloudWatchLogsConfigProperty{
//   					LogGroupArn: jsii.String("logGroupArn"),
//   					SamplingRate: jsii.Number(123),
//   					Status: jsii.String("status"),
//   				},
//   				S3Config: &AccessLogS3ConfigProperty{
//   					BucketArn: jsii.String("bucketArn"),
//   					SamplingRate: jsii.Number(123),
//   					Status: jsii.String("status"),
//   				},
//   			},
//   			EnvironmentAliasConfig: &EnvironmentAliasConfigProperty{
//   				RoutingMode: jsii.String("routingMode"),
//   			},
//   			SkewProtectionConfig: &SkewProtectionConfigProperty{
//   				CookieMaxAgeSeconds: jsii.Number(123),
//   				Status: jsii.String("status"),
//   			},
//   		},
//   	},
//   	ProductionEnvironment: &PrescribedEnvironmentProperty{
//   		Backend: &EnvironmentBackendProperty{
//   			Auth: auth,
//   			Database: &DatabaseConfigProperty{
//   				BackupRetentionDays: jsii.Number(123),
//   				MaxBackendCapacityUnits: jsii.Number(123),
//   			},
//   			DatabaseLogConfig: &DatabaseLogConfigProperty{
//   				CloudWatchLogsConfig: &DatabaseCloudWatchLogsConfigProperty{
//   					LogGroupArn: jsii.String("logGroupArn"),
//   					SamplingRate: jsii.Number(123),
//   					Status: jsii.String("status"),
//   				},
//   				S3Config: &DatabaseS3ConfigProperty{
//   					BucketArn: jsii.String("bucketArn"),
//   					SamplingRate: jsii.Number(123),
//   					Status: jsii.String("status"),
//   				},
//   			},
//   		},
//   		CreatedAt: jsii.String("createdAt"),
//   		EnvironmentArn: jsii.String("environmentArn"),
//   		EnvironmentName: jsii.String("environmentName"),
//   		EnvironmentRoleArn: jsii.String("environmentRoleArn"),
//   		EnvironmentRolePermissionMode: jsii.String("environmentRolePermissionMode"),
//   		EnvironmentVariables: &[]interface{}{
//   			&EnvironmentVariableProperty{
//   				Comment: jsii.String("comment"),
//   				Key: jsii.String("key"),
//   				Scope: jsii.String("scope"),
//   				Type: jsii.String("type"),
//   				Value: jsii.String("value"),
//   			},
//   		},
//   		GradualRolloutConfig: &GradualRolloutConfigProperty{
//   			PresetConfig: &PresetConfigProperty{
//   				Preset: jsii.String("preset"),
//   			},
//   		},
//   		NetworkConfig: &NetworkConfigProperty{
//   			BuildNetworkConnectorArn: jsii.String("buildNetworkConnectorArn"),
//   			ComputeNetworkConnectorArn: jsii.String("computeNetworkConnectorArn"),
//   		},
//   		SourceConfig: &EnvironmentSourceConfigProperty{
//   			GitSource: &GitSourceProperty{
//   				BranchMatchPatterns: &[]*string{
//   					jsii.String("branchMatchPatterns"),
//   				},
//   				DeploymentTriggerEvents: &[]*string{
//   					jsii.String("deploymentTriggerEvents"),
//   				},
//   			},
//   		},
//   		WafLogConfigs: &[]interface{}{
//   			&WafLogConfigProperty{
//   				CloudWatchLogsConfig: &WafCloudWatchLogsConfigProperty{
//   					LogGroupArn: jsii.String("logGroupArn"),
//   					SamplingRate: jsii.Number(123),
//   					Scope: jsii.String("scope"),
//   					Status: jsii.String("status"),
//   				},
//   				S3Config: &WafS3ConfigProperty{
//   					BucketArn: jsii.String("bucketArn"),
//   					SamplingRate: jsii.Number(123),
//   					Scope: jsii.String("scope"),
//   					Status: jsii.String("status"),
//   				},
//   			},
//   		},
//   		Web: &EnvironmentWebProperty{
//   			AccessLogConfig: &AccessLogConfigProperty{
//   				CloudWatchLogsConfig: &AccessLogCloudWatchLogsConfigProperty{
//   					LogGroupArn: jsii.String("logGroupArn"),
//   					SamplingRate: jsii.Number(123),
//   					Status: jsii.String("status"),
//   				},
//   				S3Config: &AccessLogS3ConfigProperty{
//   					BucketArn: jsii.String("bucketArn"),
//   					SamplingRate: jsii.Number(123),
//   					Status: jsii.String("status"),
//   				},
//   			},
//   			EnvironmentAliasConfig: &EnvironmentAliasConfigProperty{
//   				RoutingMode: jsii.String("routingMode"),
//   			},
//   			SkewProtectionConfig: &SkewProtectionConfigProperty{
//   				CookieMaxAgeSeconds: jsii.Number(123),
//   				Status: jsii.String("status"),
//   			},
//   		},
//   	},
//   	SourceConfig: &AppSourceConfigProperty{
//   		GitHubSource: &GitHubSourceProperty{
//   			ProductionBranch: jsii.String("productionBranch"),
//   			RepositoryUrl: jsii.String("repositoryUrl"),
//   		},
//   		GitLabSource: &GitLabSourceProperty{
//   			Owner: jsii.String("owner"),
//   			ProductionBranch: jsii.String("productionBranch"),
//   			RepositoryUrl: jsii.String("repositoryUrl"),
//   		},
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	Web: &AppWebProperty{
//   		BuildConfig: &BuildConfigProperty{
//   			BuildCommand: jsii.String("buildCommand"),
//   			InstallCommand: jsii.String("installCommand"),
//   			OutputDirectory: jsii.String("outputDirectory"),
//   			RootDirectory: jsii.String("rootDirectory"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-app.html
//
type CfnAppMixinProps struct {
	// The name of the app.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-app.html#cfn-amplifygen3-app-appname
	//
	AppName *string `field:"optional" json:"appName" yaml:"appName"`
	// The app's backend.
	//
	// An empty object adds a backend with default settings. Removing it deletes the backend and its data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-app.html#cfn-amplifygen3-app-backend
	//
	Backend interface{} `field:"optional" json:"backend" yaml:"backend"`
	// Configuration of one of the two environments that every app has.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-app.html#cfn-amplifygen3-app-previewenvironment
	//
	PreviewEnvironment interface{} `field:"optional" json:"previewEnvironment" yaml:"previewEnvironment"`
	// Configuration of one of the two environments that every app has.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-app.html#cfn-amplifygen3-app-productionenvironment
	//
	ProductionEnvironment interface{} `field:"optional" json:"productionEnvironment" yaml:"productionEnvironment"`
	// The Git repository the app builds from.
	//
	// Specify exactly one source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-app.html#cfn-amplifygen3-app-sourceconfig
	//
	SourceConfig interface{} `field:"optional" json:"sourceConfig" yaml:"sourceConfig"`
	// Tags to apply to the resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-app.html#cfn-amplifygen3-app-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// Web hosting settings for the app.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-app.html#cfn-amplifygen3-app-web
	//
	Web interface{} `field:"optional" json:"web" yaml:"web"`
}

