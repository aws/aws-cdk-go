package awsamplifygen3

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsamplifygen3/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::AmplifyGen3::Environment, a custom environment of an AWS Amplify Gen 3 app.
//
// The production and preview environments that every app has are configured on AWS::AmplifyGen3::App.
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
//   cfnEnvironmentPropsMixin := awscdkcfnpropertymixins.Aws_amplifygen3.NewCfnEnvironmentPropsMixin(&CfnEnvironmentMixinProps{
//   	AppName: jsii.String("appName"),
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
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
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
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-environment.html
//
type CfnEnvironmentPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnEnvironmentMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnEnvironmentPropsMixin
type jsiiProxy_CfnEnvironmentPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnEnvironmentPropsMixin) Props() *CfnEnvironmentMixinProps {
	var returns *CfnEnvironmentMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnEnvironmentPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::AmplifyGen3::Environment`.
func NewCfnEnvironmentPropsMixin(props *CfnEnvironmentMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnEnvironmentPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnEnvironmentPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnEnvironmentPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::AmplifyGen3::Environment`.
func NewCfnEnvironmentPropsMixin_Override(c CfnEnvironmentPropsMixin, props *CfnEnvironmentMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnEnvironmentPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnEnvironmentPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnEnvironmentPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnEnvironmentPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnEnvironmentPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

