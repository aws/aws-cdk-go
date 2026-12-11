package awsgamelift

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsgamelift/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The `AWS::GameLift::Fleet` resource creates an Amazon GameLift (GameLift) fleet to host custom game server or Realtime Servers.
//
// A fleet is a set of EC2 instances, configured with instructions to run game servers on each instance.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnFleetPropsMixin := awscdkcfnpropertymixins.Aws_gamelift.NewCfnFleetPropsMixin(&CfnFleetMixinProps{
//   	AnywhereConfiguration: &AnywhereConfigurationProperty{
//   		Cost: jsii.String("cost"),
//   	},
//   	ApplyCapacity: jsii.String("applyCapacity"),
//   	BuildId: jsii.String("buildId"),
//   	CertificateConfiguration: &CertificateConfigurationProperty{
//   		CertificateType: jsii.String("certificateType"),
//   	},
//   	ComputeType: jsii.String("computeType"),
//   	Description: jsii.String("description"),
//   	DesiredEc2Instances: jsii.Number(123),
//   	Ec2InboundPermissions: &[]interface{}{
//   		&IpPermissionProperty{
//   			FromPort: jsii.Number(123),
//   			IpRange: jsii.String("ipRange"),
//   			Protocol: jsii.String("protocol"),
//   			ToPort: jsii.Number(123),
//   		},
//   	},
//   	Ec2InstanceType: jsii.String("ec2InstanceType"),
//   	FleetType: jsii.String("fleetType"),
//   	InstanceRoleArn: jsii.String("instanceRoleArn"),
//   	InstanceRoleCredentialsProvider: jsii.String("instanceRoleCredentialsProvider"),
//   	Locations: &[]interface{}{
//   		&LocationConfigurationProperty{
//   			Location: jsii.String("location"),
//   			LocationCapacity: &LocationCapacityProperty{
//   				DesiredEc2Instances: jsii.Number(123),
//   				ManagedCapacityConfiguration: &ManagedCapacityConfigurationProperty{
//   					ScaleInAfterInactivityMinutes: jsii.Number(123),
//   					ZeroCapacityStrategy: jsii.String("zeroCapacityStrategy"),
//   				},
//   				MaxSize: jsii.Number(123),
//   				MinSize: jsii.Number(123),
//   			},
//   			PlayerGatewayStatus: jsii.String("playerGatewayStatus"),
//   		},
//   	},
//   	LogPaths: &[]*string{
//   		jsii.String("logPaths"),
//   	},
//   	MaxSize: jsii.Number(123),
//   	MetricGroups: &[]*string{
//   		jsii.String("metricGroups"),
//   	},
//   	MinSize: jsii.Number(123),
//   	Name: jsii.String("name"),
//   	NewGameSessionProtectionPolicy: jsii.String("newGameSessionProtectionPolicy"),
//   	PeerVpcAwsAccountId: jsii.String("peerVpcAwsAccountId"),
//   	PeerVpcId: jsii.String("peerVpcId"),
//   	PlayerGatewayConfiguration: &PlayerGatewayConfigurationProperty{
//   		GameServerIpProtocolSupported: jsii.String("gameServerIpProtocolSupported"),
//   	},
//   	PlayerGatewayMode: jsii.String("playerGatewayMode"),
//   	ResourceCreationLimitPolicy: &ResourceCreationLimitPolicyProperty{
//   		NewGameSessionsPerCreator: jsii.Number(123),
//   		PolicyPeriodInMinutes: jsii.Number(123),
//   	},
//   	RuntimeConfiguration: &RuntimeConfigurationProperty{
//   		GameSessionActivationTimeoutSeconds: jsii.Number(123),
//   		MaxConcurrentGameSessionActivations: jsii.Number(123),
//   		ServerProcesses: &[]interface{}{
//   			&ServerProcessProperty{
//   				ConcurrentExecutions: jsii.Number(123),
//   				LaunchPath: jsii.String("launchPath"),
//   				Parameters: jsii.String("parameters"),
//   			},
//   		},
//   	},
//   	ScalingPolicies: &[]interface{}{
//   		&ScalingPolicyProperty{
//   			ComparisonOperator: jsii.String("comparisonOperator"),
//   			EvaluationPeriods: jsii.Number(123),
//   			Location: jsii.String("location"),
//   			MetricName: jsii.String("metricName"),
//   			Name: jsii.String("name"),
//   			PolicyType: jsii.String("policyType"),
//   			ScalingAdjustment: jsii.Number(123),
//   			ScalingAdjustmentType: jsii.String("scalingAdjustmentType"),
//   			Status: jsii.String("status"),
//   			TargetConfiguration: &TargetConfigurationProperty{
//   				TargetValue: jsii.Number(123),
//   			},
//   			Threshold: jsii.Number(123),
//   			UpdateStatus: jsii.String("updateStatus"),
//   		},
//   	},
//   	ScriptId: jsii.String("scriptId"),
//   	ServerLaunchParameters: jsii.String("serverLaunchParameters"),
//   	ServerLaunchPath: jsii.String("serverLaunchPath"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-gamelift-fleet.html
//
type CfnFleetPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnFleetMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnFleetPropsMixin
type jsiiProxy_CfnFleetPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnFleetPropsMixin) Props() *CfnFleetMixinProps {
	var returns *CfnFleetMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnFleetPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::GameLift::Fleet`.
func NewCfnFleetPropsMixin(props *CfnFleetMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnFleetPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnFleetPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnFleetPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_gamelift.CfnFleetPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::GameLift::Fleet`.
func NewCfnFleetPropsMixin_Override(c CfnFleetPropsMixin, props *CfnFleetMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_gamelift.CfnFleetPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnFleetPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnFleetPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_gamelift.CfnFleetPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnFleetPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_gamelift.CfnFleetPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnFleetPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnFleetPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

