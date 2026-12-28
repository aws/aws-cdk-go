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
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   declare const onDemand: any;
//   declare const spot: any;
//   const cfnClusterPropsMixin = new sagemaker.CfnClusterPropsMixin({
//     autoScaling: {
//       autoScalerType: 'autoScalerType',
//       mode: 'mode',
//     },
//     clusterName: 'clusterName',
//     clusterRole: 'clusterRole',
//     instanceGroups: [{
//       autoPatchConfig: {
//         deploymentConfig: {
//           autoRollbackConfiguration: [{
//             alarmName: 'alarmName',
//           }],
//           rollingUpdatePolicy: {
//             maximumBatchSize: {
//               type: 'type',
//               value: 123,
//             },
//             rollbackMaximumBatchSize: {
//               type: 'type',
//               value: 123,
//             },
//           },
//           waitIntervalInSeconds: 123,
//         },
//         drainPolicy: {
//           drainTimeoutInSeconds: 123,
//           onDrainTimeout: 'onDrainTimeout',
//         },
//         idleWaitWindowInSeconds: 123,
//         patchingStrategy: 'patchingStrategy',
//         patchSchedule: {
//           nextPatchDate: 'nextPatchDate',
//         },
//       },
//       capacityRequirements: {
//         onDemand: onDemand,
//         spot: spot,
//       },
//       currentCount: 123,
//       deploymentConfig: {
//         autoRollbackConfiguration: [{
//           alarmName: 'alarmName',
//         }],
//         rollingUpdatePolicy: {
//           maximumBatchSize: {
//             type: 'type',
//             value: 123,
//           },
//           rollbackMaximumBatchSize: {
//             type: 'type',
//             value: 123,
//           },
//         },
//         waitIntervalInSeconds: 123,
//       },
//       executionRole: 'executionRole',
//       imageId: 'imageId',
//       imageReleaseVersion: 'imageReleaseVersion',
//       instanceCount: 123,
//       instanceGroupName: 'instanceGroupName',
//       instanceRequirements: {
//         instanceTypes: ['instanceTypes'],
//       },
//       instanceStorageConfigs: [{
//         ebsVolumeConfig: {
//           rootVolume: false,
//           volumeKmsKeyId: 'volumeKmsKeyId',
//           volumeSizeInGb: 123,
//         },
//         fsxLustreConfig: {
//           dnsName: 'dnsName',
//           mountName: 'mountName',
//           mountPath: 'mountPath',
//         },
//         fsxOpenZfsConfig: {
//           dnsName: 'dnsName',
//           mountPath: 'mountPath',
//         },
//       }],
//       instanceType: 'instanceType',
//       kubernetesConfig: {
//         labels: {
//           labelsKey: 'labels',
//         },
//         taints: [{
//           effect: 'effect',
//           key: 'key',
//           value: 'value',
//         }],
//       },
//       lifeCycleConfig: {
//         onCreate: 'onCreate',
//         onInitComplete: 'onInitComplete',
//         sourceS3Uri: 'sourceS3Uri',
//       },
//       minInstanceCount: 123,
//       networkInterface: {
//         interfaceType: 'interfaceType',
//       },
//       onStartDeepHealthChecks: ['onStartDeepHealthChecks'],
//       overrideVpcConfig: {
//         securityGroupIds: ['securityGroupIds'],
//         subnets: ['subnets'],
//       },
//       scheduledUpdateConfig: {
//         deploymentConfig: {
//           autoRollbackConfiguration: [{
//             alarmName: 'alarmName',
//           }],
//           rollingUpdatePolicy: {
//             maximumBatchSize: {
//               type: 'type',
//               value: 123,
//             },
//             rollbackMaximumBatchSize: {
//               type: 'type',
//               value: 123,
//             },
//           },
//           waitIntervalInSeconds: 123,
//         },
//         scheduleExpression: 'scheduleExpression',
//       },
//       slurmConfig: {
//         nodeType: 'nodeType',
//         partitionNames: ['partitionNames'],
//       },
//       threadsPerCore: 123,
//       trainingPlanArn: 'trainingPlanArn',
//     }],
//     nodeProvisioningMode: 'nodeProvisioningMode',
//     nodeRecovery: 'nodeRecovery',
//     orchestrator: {
//       eks: {
//         clusterArn: 'clusterArn',
//       },
//       slurm: {
//         accountingDatabase: {
//           endpoint: 'endpoint',
//           name: 'name',
//           port: 123,
//           secretArn: 'secretArn',
//         },
//         slurmConfigStrategy: 'slurmConfigStrategy',
//       },
//     },
//     restrictedInstanceGroups: [{
//       currentCount: 123,
//       environmentConfig: {
//         fSxLustreConfig: {
//           perUnitStorageThroughput: 123,
//           sizeInGiB: 123,
//         },
//       },
//       executionRole: 'executionRole',
//       instanceCount: 123,
//       instanceGroupName: 'instanceGroupName',
//       instanceStorageConfigs: [{
//         ebsVolumeConfig: {
//           rootVolume: false,
//           volumeKmsKeyId: 'volumeKmsKeyId',
//           volumeSizeInGb: 123,
//         },
//         fsxLustreConfig: {
//           dnsName: 'dnsName',
//           mountName: 'mountName',
//           mountPath: 'mountPath',
//         },
//         fsxOpenZfsConfig: {
//           dnsName: 'dnsName',
//           mountPath: 'mountPath',
//         },
//       }],
//       instanceType: 'instanceType',
//       onStartDeepHealthChecks: ['onStartDeepHealthChecks'],
//       overrideVpcConfig: {
//         securityGroupIds: ['securityGroupIds'],
//         subnets: ['subnets'],
//       },
//       threadsPerCore: 123,
//       trainingPlanArn: 'trainingPlanArn',
//     }],
//     restrictedInstanceGroupsConfig: {
//       sharedEnvironmentConfig: {
//         fSxLustreConfig: {
//           perUnitStorageThroughput: 123,
//           sizeInGiB: 123,
//         },
//         fSxLustreDeletionPolicy: 'fSxLustreDeletionPolicy',
//       },
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     tieredStorageConfig: {
//       instanceMemoryAllocationPercentage: 123,
//       mode: 'mode',
//     },
//     vpcConfig: {
//       securityGroupIds: ['securityGroupIds'],
//       subnets: ['subnets'],
//     },
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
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

