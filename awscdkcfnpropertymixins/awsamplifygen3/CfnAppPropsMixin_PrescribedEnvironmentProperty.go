package awsamplifygen3


// Configuration of one of the two environments that every app has.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var auth interface{}
//
//   prescribedEnvironmentProperty := &PrescribedEnvironmentProperty{
//   	Backend: &EnvironmentBackendProperty{
//   		Auth: auth,
//   		Database: &DatabaseConfigProperty{
//   			BackupRetentionDays: jsii.Number(123),
//   			MaxBackendCapacityUnits: jsii.Number(123),
//   		},
//   		DatabaseLogConfig: &DatabaseLogConfigProperty{
//   			CloudWatchLogsConfig: &DatabaseCloudWatchLogsConfigProperty{
//   				LogGroupArn: jsii.String("logGroupArn"),
//   				SamplingRate: jsii.Number(123),
//   				Status: jsii.String("status"),
//   			},
//   			S3Config: &DatabaseS3ConfigProperty{
//   				BucketArn: jsii.String("bucketArn"),
//   				SamplingRate: jsii.Number(123),
//   				Status: jsii.String("status"),
//   			},
//   		},
//   	},
//   	CreatedAt: jsii.String("createdAt"),
//   	EnvironmentArn: jsii.String("environmentArn"),
//   	EnvironmentName: jsii.String("environmentName"),
//   	EnvironmentRoleArn: jsii.String("environmentRoleArn"),
//   	EnvironmentRolePermissionMode: jsii.String("environmentRolePermissionMode"),
//   	EnvironmentVariables: &[]interface{}{
//   		&EnvironmentVariableProperty{
//   			Comment: jsii.String("comment"),
//   			Key: jsii.String("key"),
//   			Scope: jsii.String("scope"),
//   			Type: jsii.String("type"),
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
//   			DeploymentTriggerEvents: &[]*string{
//   				jsii.String("deploymentTriggerEvents"),
//   			},
//   		},
//   	},
//   	WafLogConfigs: &[]interface{}{
//   		&WafLogConfigProperty{
//   			CloudWatchLogsConfig: &WafCloudWatchLogsConfigProperty{
//   				LogGroupArn: jsii.String("logGroupArn"),
//   				SamplingRate: jsii.Number(123),
//   				Scope: jsii.String("scope"),
//   				Status: jsii.String("status"),
//   			},
//   			S3Config: &WafS3ConfigProperty{
//   				BucketArn: jsii.String("bucketArn"),
//   				SamplingRate: jsii.Number(123),
//   				Scope: jsii.String("scope"),
//   				Status: jsii.String("status"),
//   			},
//   		},
//   	},
//   	Web: &EnvironmentWebProperty{
//   		AccessLogConfig: &AccessLogConfigProperty{
//   			CloudWatchLogsConfig: &AccessLogCloudWatchLogsConfigProperty{
//   				LogGroupArn: jsii.String("logGroupArn"),
//   				SamplingRate: jsii.Number(123),
//   				Status: jsii.String("status"),
//   			},
//   			S3Config: &AccessLogS3ConfigProperty{
//   				BucketArn: jsii.String("bucketArn"),
//   				SamplingRate: jsii.Number(123),
//   				Status: jsii.String("status"),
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-prescribedenvironment.html
//
type CfnAppPropsMixin_PrescribedEnvironmentProperty struct {
	// Backend settings for the environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-prescribedenvironment.html#cfn-amplifygen3-app-prescribedenvironment-backend
	//
	Backend interface{} `field:"optional" json:"backend" yaml:"backend"`
	// When the environment was created.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-prescribedenvironment.html#cfn-amplifygen3-app-prescribedenvironment-createdat
	//
	CreatedAt *string `field:"optional" json:"createdAt" yaml:"createdAt"`
	// The ARN of the environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-prescribedenvironment.html#cfn-amplifygen3-app-prescribedenvironment-environmentarn
	//
	EnvironmentArn *string `field:"optional" json:"environmentArn" yaml:"environmentArn"`
	// The name of the environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-prescribedenvironment.html#cfn-amplifygen3-app-prescribedenvironment-environmentname
	//
	EnvironmentName *string `field:"optional" json:"environmentName" yaml:"environmentName"`
	// The ARN of the IAM role that the environment's compute assumes.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-prescribedenvironment.html#cfn-amplifygen3-app-prescribedenvironment-environmentrolearn
	//
	EnvironmentRoleArn *string `field:"optional" json:"environmentRoleArn" yaml:"environmentRoleArn"`
	// SCOPED limits the role with session policies;
	//
	// FULL assumes it with its full permissions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-prescribedenvironment.html#cfn-amplifygen3-app-prescribedenvironment-environmentrolepermissionmode
	//
	EnvironmentRolePermissionMode *string `field:"optional" json:"environmentRolePermissionMode" yaml:"environmentRolePermissionMode"`
	// Environment variables for the environment.
	//
	// Changes take effect on the next deployment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-prescribedenvironment.html#cfn-amplifygen3-app-prescribedenvironment-environmentvariables
	//
	EnvironmentVariables interface{} `field:"optional" json:"environmentVariables" yaml:"environmentVariables"`
	// How deployments roll out to the environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-prescribedenvironment.html#cfn-amplifygen3-app-prescribedenvironment-gradualrolloutconfig
	//
	GradualRolloutConfig interface{} `field:"optional" json:"gradualRolloutConfig" yaml:"gradualRolloutConfig"`
	// The network connectors that the environment's build and runtime compute use.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-prescribedenvironment.html#cfn-amplifygen3-app-prescribedenvironment-networkconfig
	//
	NetworkConfig interface{} `field:"optional" json:"networkConfig" yaml:"networkConfig"`
	// The source configuration of the environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-prescribedenvironment.html#cfn-amplifygen3-app-prescribedenvironment-sourceconfig
	//
	SourceConfig interface{} `field:"optional" json:"sourceConfig" yaml:"sourceConfig"`
	// WAF log delivery settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-prescribedenvironment.html#cfn-amplifygen3-app-prescribedenvironment-waflogconfigs
	//
	WafLogConfigs interface{} `field:"optional" json:"wafLogConfigs" yaml:"wafLogConfigs"`
	// Web hosting settings for the environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-prescribedenvironment.html#cfn-amplifygen3-app-prescribedenvironment-web
	//
	Web interface{} `field:"optional" json:"web" yaml:"web"`
}

