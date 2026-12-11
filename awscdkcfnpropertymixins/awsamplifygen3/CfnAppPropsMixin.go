package awsamplifygen3

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsamplifygen3/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::AmplifyGen3::App, an AWS Amplify Gen 3 app with its production and preview environments.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var auth interface{}
//   var mergeStrategy IMergeStrategy
//
//   cfnAppPropsMixin := awscdkcfnpropertymixins.Aws_amplifygen3.NewCfnAppPropsMixin(&CfnAppMixinProps{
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
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-app.html
//
type CfnAppPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnAppMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnAppPropsMixin
type jsiiProxy_CfnAppPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnAppPropsMixin) Props() *CfnAppMixinProps {
	var returns *CfnAppMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAppPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::AmplifyGen3::App`.
func NewCfnAppPropsMixin(props *CfnAppMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnAppPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnAppPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnAppPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::AmplifyGen3::App`.
func NewCfnAppPropsMixin_Override(c CfnAppPropsMixin, props *CfnAppMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnAppPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnAppPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnAppPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnAppPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnAppPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

