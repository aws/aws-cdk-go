package awsbedrockagentcore

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsbedrockagentcore/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::BedrockAgentCore::CapacityProvider.
//
// A capacity provider defines the compute resources (EC2) used to run Amazon Bedrock AgentCore agent runtimes.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnCapacityProviderPropsMixin := awscdkcfnpropertymixins.Aws_bedrockagentcore.NewCfnCapacityProviderPropsMixin(&CfnCapacityProviderMixinProps{
//   	ComputeConfiguration: &ComputeConfigurationProperty{
//   		Ec2Configuration: &Ec2ConfigurationProperty{
//   			LaunchTemplateSource: &LaunchTemplateSourceProperty{
//   				LaunchParameters: &LaunchParametersProperty{
//   					CapacityReservationSpecification: &CapacityReservationSpecificationProperty{
//   						CapacityReservationPreference: jsii.String("capacityReservationPreference"),
//   						CapacityReservationTarget: &CapacityReservationTargetProperty{
//   							CapacityReservationId: jsii.String("capacityReservationId"),
//   							CapacityReservationResourceGroupArn: jsii.String("capacityReservationResourceGroupArn"),
//   						},
//   					},
//   					CpuOptions: &CpuOptionsProperty{
//   						NestedVirtualization: jsii.String("nestedVirtualization"),
//   					},
//   					EphemeralVolumes: &[]interface{}{
//   						&EphemeralBlockDeviceMappingProperty{
//   							DeviceName: jsii.String("deviceName"),
//   							Ebs: &EphemeralEBSVolumeConfigurationProperty{
//   								EbsCardIndex: jsii.Number(123),
//   								Encrypted: jsii.Boolean(false),
//   								Iops: jsii.Number(123),
//   								KmsKeyId: jsii.String("kmsKeyId"),
//   								SnapshotId: jsii.String("snapshotId"),
//   								Throughput: jsii.Number(123),
//   								VolumeInitializationRate: jsii.Number(123),
//   								VolumeSize: jsii.Number(123),
//   								VolumeType: jsii.String("volumeType"),
//   							},
//   							VirtualName: jsii.String("virtualName"),
//   						},
//   					},
//   					InstanceProfileArn: jsii.String("instanceProfileArn"),
//   					InstanceRequirements: &InstanceRequirementsProperty{
//   						AllowedInstanceTypes: &[]*string{
//   							jsii.String("allowedInstanceTypes"),
//   						},
//   					},
//   					LicenseSpecifications: &[]interface{}{
//   						&LicenseSpecificationProperty{
//   							LicenseConfigurationArn: jsii.String("licenseConfigurationArn"),
//   						},
//   					},
//   					Monitoring: jsii.String("monitoring"),
//   					OperatingSystem: jsii.String("operatingSystem"),
//   					PropagatedTags: map[string]*string{
//   						"propagatedTagsKey": jsii.String("propagatedTags"),
//   					},
//   					SshKeyName: jsii.String("sshKeyName"),
//   				},
//   			},
//   			LifecycleConfiguration: &InstanceLifecycleConfigurationProperty{
//   				IdleInstanceTimeout: jsii.Number(123),
//   				MaxLifetime: jsii.Number(123),
//   			},
//   			RootVolume: &RootVolumeConfigurationProperty{
//   				Encrypted: jsii.Boolean(false),
//   				FreeSpaceGiB: jsii.Number(123),
//   				Iops: jsii.Number(123),
//   				KmsKeyId: jsii.String("kmsKeyId"),
//   				Throughput: jsii.Number(123),
//   				VolumeType: jsii.String("volumeType"),
//   			},
//   			Volumes: &[]interface{}{
//   				&VolumeConfigurationProperty{
//   					EbsConfiguration: &EbsVolumeConfigurationProperty{
//   						Encrypted: jsii.Boolean(false),
//   						Iops: jsii.Number(123),
//   						KmsKeyId: jsii.String("kmsKeyId"),
//   						Name: jsii.String("name"),
//   						SizeGiB: jsii.Number(123),
//   						SnapshotId: jsii.String("snapshotId"),
//   						Throughput: jsii.Number(123),
//   						VolumeType: jsii.String("volumeType"),
//   					},
//   				},
//   			},
//   			VpcConfiguration: &VpcConfigurationProperty{
//   				SecurityGroups: &[]*string{
//   					jsii.String("securityGroups"),
//   				},
//   				Subnets: &[]*string{
//   					jsii.String("subnets"),
//   				},
//   			},
//   		},
//   	},
//   	Description: jsii.String("description"),
//   	Name: jsii.String("name"),
//   	PermissionsConfiguration: &PermissionsConfigurationProperty{
//   		CapacityProviderOperatorRoleArn: jsii.String("capacityProviderOperatorRoleArn"),
//   	},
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-bedrockagentcore-capacityprovider.html
//
type CfnCapacityProviderPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnCapacityProviderMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnCapacityProviderPropsMixin
type jsiiProxy_CfnCapacityProviderPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnCapacityProviderPropsMixin) Props() *CfnCapacityProviderMixinProps {
	var returns *CfnCapacityProviderMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCapacityProviderPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::BedrockAgentCore::CapacityProvider`.
func NewCfnCapacityProviderPropsMixin(props *CfnCapacityProviderMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnCapacityProviderPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnCapacityProviderPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnCapacityProviderPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_bedrockagentcore.CfnCapacityProviderPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::BedrockAgentCore::CapacityProvider`.
func NewCfnCapacityProviderPropsMixin_Override(c CfnCapacityProviderPropsMixin, props *CfnCapacityProviderMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_bedrockagentcore.CfnCapacityProviderPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnCapacityProviderPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnCapacityProviderPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_bedrockagentcore.CfnCapacityProviderPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnCapacityProviderPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_bedrockagentcore.CfnCapacityProviderPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnCapacityProviderPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnCapacityProviderPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

