package awssagemaker

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssagemaker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates an Amazon SageMaker HyperPod cluster.
//
// SageMaker HyperPod is a capability of SageMaker for creating and managing persistent clusters for developing large machine learning models, such as large language models (LLMs) and diffusion models. To learn more, see [Amazon SageMaker HyperPod](https://docs.aws.amazon.com/sagemaker/latest/dg/sagemaker-hyperpod.html) in the *Amazon SageMaker Developer Guide* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//   var onDemand interface{}
//   var spot interface{}
//
//   cfnClusterPropsMixin := awscdkcfnpropertymixins.Aws_sagemaker.NewCfnClusterPropsMixin(&CfnClusterMixinProps{
//   	AutoScaling: &ClusterAutoScalingConfigProperty{
//   		AutoScalerType: jsii.String("autoScalerType"),
//   		Mode: jsii.String("mode"),
//   	},
//   	ClusterName: jsii.String("clusterName"),
//   	ClusterRole: jsii.String("clusterRole"),
//   	InstanceGroups: &[]interface{}{
//   		&ClusterInstanceGroupProperty{
//   			AutoPatchConfig: &AutoPatchConfigProperty{
//   				DeploymentConfig: &DeploymentConfigProperty{
//   					AutoRollbackConfiguration: &[]interface{}{
//   						&AlarmDetailsProperty{
//   							AlarmName: jsii.String("alarmName"),
//   						},
//   					},
//   					RollingUpdatePolicy: &RollingUpdatePolicyProperty{
//   						MaximumBatchSize: &CapacitySizeConfigProperty{
//   							Type: jsii.String("type"),
//   							Value: jsii.Number(123),
//   						},
//   						RollbackMaximumBatchSize: &CapacitySizeConfigProperty{
//   							Type: jsii.String("type"),
//   							Value: jsii.Number(123),
//   						},
//   					},
//   					WaitIntervalInSeconds: jsii.Number(123),
//   				},
//   				DrainPolicy: &DrainPolicyProperty{
//   					DrainTimeoutInSeconds: jsii.Number(123),
//   					OnDrainTimeout: jsii.String("onDrainTimeout"),
//   				},
//   				IdleWaitWindowInSeconds: jsii.Number(123),
//   				PatchingStrategy: jsii.String("patchingStrategy"),
//   				PatchSchedule: &PatchScheduleProperty{
//   					NextPatchDate: jsii.String("nextPatchDate"),
//   				},
//   			},
//   			CapacityRequirements: &ClusterCapacityRequirementsProperty{
//   				OnDemand: onDemand,
//   				Spot: spot,
//   			},
//   			CurrentCount: jsii.Number(123),
//   			DeploymentConfig: &DeploymentConfigProperty{
//   				AutoRollbackConfiguration: &[]interface{}{
//   					&AlarmDetailsProperty{
//   						AlarmName: jsii.String("alarmName"),
//   					},
//   				},
//   				RollingUpdatePolicy: &RollingUpdatePolicyProperty{
//   					MaximumBatchSize: &CapacitySizeConfigProperty{
//   						Type: jsii.String("type"),
//   						Value: jsii.Number(123),
//   					},
//   					RollbackMaximumBatchSize: &CapacitySizeConfigProperty{
//   						Type: jsii.String("type"),
//   						Value: jsii.Number(123),
//   					},
//   				},
//   				WaitIntervalInSeconds: jsii.Number(123),
//   			},
//   			ExecutionRole: jsii.String("executionRole"),
//   			ImageId: jsii.String("imageId"),
//   			ImageReleaseVersion: jsii.String("imageReleaseVersion"),
//   			InstanceCount: jsii.Number(123),
//   			InstanceGroupName: jsii.String("instanceGroupName"),
//   			InstanceRequirements: &InstanceRequirementsProperty{
//   				InstanceTypes: &[]*string{
//   					jsii.String("instanceTypes"),
//   				},
//   			},
//   			InstanceStorageConfigs: &[]interface{}{
//   				&ClusterInstanceStorageConfigProperty{
//   					EbsVolumeConfig: &ClusterEbsVolumeConfigProperty{
//   						RootVolume: jsii.Boolean(false),
//   						VolumeKmsKeyId: jsii.String("volumeKmsKeyId"),
//   						VolumeSizeInGb: jsii.Number(123),
//   					},
//   					FsxLustreConfig: &ClusterFsxLustreConfigProperty{
//   						DnsName: jsii.String("dnsName"),
//   						MountName: jsii.String("mountName"),
//   						MountPath: jsii.String("mountPath"),
//   					},
//   					FsxOpenZfsConfig: &ClusterFsxOpenZfsConfigProperty{
//   						DnsName: jsii.String("dnsName"),
//   						MountPath: jsii.String("mountPath"),
//   					},
//   				},
//   			},
//   			InstanceType: jsii.String("instanceType"),
//   			KubernetesConfig: &ClusterKubernetesConfigProperty{
//   				Labels: map[string]*string{
//   					"labelsKey": jsii.String("labels"),
//   				},
//   				Taints: &[]interface{}{
//   					&ClusterKubernetesTaintProperty{
//   						Effect: jsii.String("effect"),
//   						Key: jsii.String("key"),
//   						Value: jsii.String("value"),
//   					},
//   				},
//   			},
//   			LifeCycleConfig: &ClusterLifeCycleConfigProperty{
//   				OnCreate: jsii.String("onCreate"),
//   				OnInitComplete: jsii.String("onInitComplete"),
//   				SourceS3Uri: jsii.String("sourceS3Uri"),
//   			},
//   			MinInstanceCount: jsii.Number(123),
//   			NetworkInterface: &ClusterNetworkInterfaceProperty{
//   				InterfaceType: jsii.String("interfaceType"),
//   			},
//   			OnStartDeepHealthChecks: &[]*string{
//   				jsii.String("onStartDeepHealthChecks"),
//   			},
//   			OverrideVpcConfig: &VpcConfigProperty{
//   				SecurityGroupIds: &[]*string{
//   					jsii.String("securityGroupIds"),
//   				},
//   				Subnets: &[]*string{
//   					jsii.String("subnets"),
//   				},
//   			},
//   			ScheduledUpdateConfig: &ScheduledUpdateConfigProperty{
//   				DeploymentConfig: &DeploymentConfigProperty{
//   					AutoRollbackConfiguration: &[]interface{}{
//   						&AlarmDetailsProperty{
//   							AlarmName: jsii.String("alarmName"),
//   						},
//   					},
//   					RollingUpdatePolicy: &RollingUpdatePolicyProperty{
//   						MaximumBatchSize: &CapacitySizeConfigProperty{
//   							Type: jsii.String("type"),
//   							Value: jsii.Number(123),
//   						},
//   						RollbackMaximumBatchSize: &CapacitySizeConfigProperty{
//   							Type: jsii.String("type"),
//   							Value: jsii.Number(123),
//   						},
//   					},
//   					WaitIntervalInSeconds: jsii.Number(123),
//   				},
//   				ScheduleExpression: jsii.String("scheduleExpression"),
//   			},
//   			SlurmConfig: &ClusterSlurmConfigProperty{
//   				NodeType: jsii.String("nodeType"),
//   				PartitionNames: &[]*string{
//   					jsii.String("partitionNames"),
//   				},
//   			},
//   			ThreadsPerCore: jsii.Number(123),
//   			TrainingPlanArn: jsii.String("trainingPlanArn"),
//   		},
//   	},
//   	NodeProvisioningMode: jsii.String("nodeProvisioningMode"),
//   	NodeRecovery: jsii.String("nodeRecovery"),
//   	Orchestrator: &OrchestratorProperty{
//   		Eks: &ClusterOrchestratorEksConfigProperty{
//   			ClusterArn: jsii.String("clusterArn"),
//   		},
//   		Slurm: &ClusterOrchestratorSlurmConfigProperty{
//   			AccountingDatabase: &ClusterAccountingDatabaseProperty{
//   				Endpoint: jsii.String("endpoint"),
//   				Name: jsii.String("name"),
//   				Port: jsii.Number(123),
//   				SecretArn: jsii.String("secretArn"),
//   			},
//   			SlurmConfigStrategy: jsii.String("slurmConfigStrategy"),
//   		},
//   	},
//   	RestrictedInstanceGroups: &[]interface{}{
//   		&ClusterRestrictedInstanceGroupProperty{
//   			CurrentCount: jsii.Number(123),
//   			EnvironmentConfig: &EnvironmentConfigProperty{
//   				FSxLustreConfig: &FSxLustreConfigProperty{
//   					PerUnitStorageThroughput: jsii.Number(123),
//   					SizeInGiB: jsii.Number(123),
//   				},
//   			},
//   			ExecutionRole: jsii.String("executionRole"),
//   			InstanceCount: jsii.Number(123),
//   			InstanceGroupName: jsii.String("instanceGroupName"),
//   			InstanceStorageConfigs: &[]interface{}{
//   				&ClusterInstanceStorageConfigProperty{
//   					EbsVolumeConfig: &ClusterEbsVolumeConfigProperty{
//   						RootVolume: jsii.Boolean(false),
//   						VolumeKmsKeyId: jsii.String("volumeKmsKeyId"),
//   						VolumeSizeInGb: jsii.Number(123),
//   					},
//   					FsxLustreConfig: &ClusterFsxLustreConfigProperty{
//   						DnsName: jsii.String("dnsName"),
//   						MountName: jsii.String("mountName"),
//   						MountPath: jsii.String("mountPath"),
//   					},
//   					FsxOpenZfsConfig: &ClusterFsxOpenZfsConfigProperty{
//   						DnsName: jsii.String("dnsName"),
//   						MountPath: jsii.String("mountPath"),
//   					},
//   				},
//   			},
//   			InstanceType: jsii.String("instanceType"),
//   			OnStartDeepHealthChecks: &[]*string{
//   				jsii.String("onStartDeepHealthChecks"),
//   			},
//   			OverrideVpcConfig: &VpcConfigProperty{
//   				SecurityGroupIds: &[]*string{
//   					jsii.String("securityGroupIds"),
//   				},
//   				Subnets: &[]*string{
//   					jsii.String("subnets"),
//   				},
//   			},
//   			ThreadsPerCore: jsii.Number(123),
//   			TrainingPlanArn: jsii.String("trainingPlanArn"),
//   		},
//   	},
//   	RestrictedInstanceGroupsConfig: &RestrictedInstanceGroupsConfigProperty{
//   		SharedEnvironmentConfig: &SharedEnvironmentConfigProperty{
//   			FSxLustreConfig: &FSxLustreConfigProperty{
//   				PerUnitStorageThroughput: jsii.Number(123),
//   				SizeInGiB: jsii.Number(123),
//   			},
//   			FSxLustreDeletionPolicy: jsii.String("fSxLustreDeletionPolicy"),
//   		},
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TieredStorageConfig: &TieredStorageConfigProperty{
//   		InstanceMemoryAllocationPercentage: jsii.Number(123),
//   		Mode: jsii.String("mode"),
//   	},
//   	VpcConfig: &VpcConfigProperty{
//   		SecurityGroupIds: &[]*string{
//   			jsii.String("securityGroupIds"),
//   		},
//   		Subnets: &[]*string{
//   			jsii.String("subnets"),
//   		},
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-cluster.html
//
type CfnClusterPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnClusterMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnClusterPropsMixin
type jsiiProxy_CfnClusterPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnClusterPropsMixin) Props() *CfnClusterMixinProps {
	var returns *CfnClusterMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnClusterPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SageMaker::Cluster`.
func NewCfnClusterPropsMixin(props *CfnClusterMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnClusterPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnClusterPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnClusterPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnClusterPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SageMaker::Cluster`.
func NewCfnClusterPropsMixin_Override(c CfnClusterPropsMixin, props *CfnClusterMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnClusterPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnClusterPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnClusterPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnClusterPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnClusterPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnClusterPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnClusterPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnClusterPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

