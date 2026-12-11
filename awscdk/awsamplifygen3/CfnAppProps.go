package awsamplifygen3

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnApp`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var auth interface{}
//
//   cfnAppProps := &CfnAppProps{
//   	AppName: jsii.String("appName"),
//   	PreviewEnvironment: &PrescribedEnvironmentProperty{
//   		EnvironmentRoleArn: jsii.String("environmentRoleArn"),
//
//   		// the properties below are optional
//   		Backend: &EnvironmentBackendProperty{
//   			Auth: auth,
//   			Database: &DatabaseConfigProperty{
//   				BackupRetentionDays: jsii.Number(123),
//   				MaxBackendCapacityUnits: jsii.Number(123),
//   			},
//   			DatabaseLogConfig: &DatabaseLogConfigProperty{
//   				CloudWatchLogsConfig: &DatabaseCloudWatchLogsConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					LogGroupArn: jsii.String("logGroupArn"),
//   					SamplingRate: jsii.Number(123),
//   				},
//   				S3Config: &DatabaseS3ConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					BucketArn: jsii.String("bucketArn"),
//   					SamplingRate: jsii.Number(123),
//   				},
//   			},
//   		},
//   		CreatedAt: jsii.String("createdAt"),
//   		EnvironmentArn: jsii.String("environmentArn"),
//   		EnvironmentName: jsii.String("environmentName"),
//   		EnvironmentRolePermissionMode: jsii.String("environmentRolePermissionMode"),
//   		EnvironmentVariables: &[]interface{}{
//   			&EnvironmentVariableProperty{
//   				Key: jsii.String("key"),
//   				Type: jsii.String("type"),
//
//   				// the properties below are optional
//   				Comment: jsii.String("comment"),
//   				Scope: jsii.String("scope"),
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
//
//   				// the properties below are optional
//   				DeploymentTriggerEvents: &[]*string{
//   					jsii.String("deploymentTriggerEvents"),
//   				},
//   			},
//   		},
//   		WafLogConfigs: &[]interface{}{
//   			&WafLogConfigProperty{
//   				CloudWatchLogsConfig: &WafCloudWatchLogsConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					LogGroupArn: jsii.String("logGroupArn"),
//   					SamplingRate: jsii.Number(123),
//   					Scope: jsii.String("scope"),
//   				},
//   				S3Config: &WafS3ConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					BucketArn: jsii.String("bucketArn"),
//   					SamplingRate: jsii.Number(123),
//   					Scope: jsii.String("scope"),
//   				},
//   			},
//   		},
//   		Web: &EnvironmentWebProperty{
//   			AccessLogConfig: &AccessLogConfigProperty{
//   				CloudWatchLogsConfig: &AccessLogCloudWatchLogsConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					LogGroupArn: jsii.String("logGroupArn"),
//   					SamplingRate: jsii.Number(123),
//   				},
//   				S3Config: &AccessLogS3ConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					BucketArn: jsii.String("bucketArn"),
//   					SamplingRate: jsii.Number(123),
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
//   		EnvironmentRoleArn: jsii.String("environmentRoleArn"),
//
//   		// the properties below are optional
//   		Backend: &EnvironmentBackendProperty{
//   			Auth: auth,
//   			Database: &DatabaseConfigProperty{
//   				BackupRetentionDays: jsii.Number(123),
//   				MaxBackendCapacityUnits: jsii.Number(123),
//   			},
//   			DatabaseLogConfig: &DatabaseLogConfigProperty{
//   				CloudWatchLogsConfig: &DatabaseCloudWatchLogsConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					LogGroupArn: jsii.String("logGroupArn"),
//   					SamplingRate: jsii.Number(123),
//   				},
//   				S3Config: &DatabaseS3ConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					BucketArn: jsii.String("bucketArn"),
//   					SamplingRate: jsii.Number(123),
//   				},
//   			},
//   		},
//   		CreatedAt: jsii.String("createdAt"),
//   		EnvironmentArn: jsii.String("environmentArn"),
//   		EnvironmentName: jsii.String("environmentName"),
//   		EnvironmentRolePermissionMode: jsii.String("environmentRolePermissionMode"),
//   		EnvironmentVariables: &[]interface{}{
//   			&EnvironmentVariableProperty{
//   				Key: jsii.String("key"),
//   				Type: jsii.String("type"),
//
//   				// the properties below are optional
//   				Comment: jsii.String("comment"),
//   				Scope: jsii.String("scope"),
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
//
//   				// the properties below are optional
//   				DeploymentTriggerEvents: &[]*string{
//   					jsii.String("deploymentTriggerEvents"),
//   				},
//   			},
//   		},
//   		WafLogConfigs: &[]interface{}{
//   			&WafLogConfigProperty{
//   				CloudWatchLogsConfig: &WafCloudWatchLogsConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					LogGroupArn: jsii.String("logGroupArn"),
//   					SamplingRate: jsii.Number(123),
//   					Scope: jsii.String("scope"),
//   				},
//   				S3Config: &WafS3ConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					BucketArn: jsii.String("bucketArn"),
//   					SamplingRate: jsii.Number(123),
//   					Scope: jsii.String("scope"),
//   				},
//   			},
//   		},
//   		Web: &EnvironmentWebProperty{
//   			AccessLogConfig: &AccessLogConfigProperty{
//   				CloudWatchLogsConfig: &AccessLogCloudWatchLogsConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					LogGroupArn: jsii.String("logGroupArn"),
//   					SamplingRate: jsii.Number(123),
//   				},
//   				S3Config: &AccessLogS3ConfigProperty{
//   					Status: jsii.String("status"),
//
//   					// the properties below are optional
//   					BucketArn: jsii.String("bucketArn"),
//   					SamplingRate: jsii.Number(123),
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
//
//   	// the properties below are optional
//   	Backend: &AppBackendProperty{
//   		MigrationsDirectory: jsii.String("migrationsDirectory"),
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
//
//   			// the properties below are optional
//   			RootDirectory: jsii.String("rootDirectory"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-app.html
//
type CfnAppProps struct {
	// The name of the app.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-app.html#cfn-amplifygen3-app-appname
	//
	AppName *string `field:"required" json:"appName" yaml:"appName"`
	// Configuration of one of the two environments that every app has.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-app.html#cfn-amplifygen3-app-previewenvironment
	//
	PreviewEnvironment interface{} `field:"required" json:"previewEnvironment" yaml:"previewEnvironment"`
	// Configuration of one of the two environments that every app has.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-app.html#cfn-amplifygen3-app-productionenvironment
	//
	ProductionEnvironment interface{} `field:"required" json:"productionEnvironment" yaml:"productionEnvironment"`
	// The app's backend.
	//
	// An empty object adds a backend with default settings. Removing it deletes the backend and its data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-app.html#cfn-amplifygen3-app-backend
	//
	Backend interface{} `field:"optional" json:"backend" yaml:"backend"`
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

