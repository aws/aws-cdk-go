package awssagemaker


// The configuration information of the instance group within the HyperPod cluster.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var onDemand interface{}
//   var spot interface{}
//
//   clusterInstanceGroupProperty := &ClusterInstanceGroupProperty{
//   	ExecutionRole: jsii.String("executionRole"),
//   	InstanceCount: jsii.Number(123),
//   	InstanceGroupName: jsii.String("instanceGroupName"),
//
//   	// the properties below are optional
//   	AutoPatchConfig: &AutoPatchConfigProperty{
//   		PatchingStrategy: jsii.String("patchingStrategy"),
//
//   		// the properties below are optional
//   		DeploymentConfig: &DeploymentConfigProperty{
//   			AutoRollbackConfiguration: &[]interface{}{
//   				&AlarmDetailsProperty{
//   					AlarmName: jsii.String("alarmName"),
//   				},
//   			},
//   			RollingUpdatePolicy: &RollingUpdatePolicyProperty{
//   				MaximumBatchSize: &CapacitySizeConfigProperty{
//   					Type: jsii.String("type"),
//   					Value: jsii.Number(123),
//   				},
//
//   				// the properties below are optional
//   				RollbackMaximumBatchSize: &CapacitySizeConfigProperty{
//   					Type: jsii.String("type"),
//   					Value: jsii.Number(123),
//   				},
//   			},
//   			WaitIntervalInSeconds: jsii.Number(123),
//   		},
//   		DrainPolicy: &DrainPolicyProperty{
//   			DrainTimeoutInSeconds: jsii.Number(123),
//   			OnDrainTimeout: jsii.String("onDrainTimeout"),
//   		},
//   		IdleWaitWindowInSeconds: jsii.Number(123),
//   		PatchSchedule: &PatchScheduleProperty{
//   			NextPatchDate: jsii.String("nextPatchDate"),
//   		},
//   	},
//   	CapacityRequirements: &ClusterCapacityRequirementsProperty{
//   		OnDemand: onDemand,
//   		Spot: spot,
//   	},
//   	CurrentCount: jsii.Number(123),
//   	DeploymentConfig: &DeploymentConfigProperty{
//   		AutoRollbackConfiguration: &[]interface{}{
//   			&AlarmDetailsProperty{
//   				AlarmName: jsii.String("alarmName"),
//   			},
//   		},
//   		RollingUpdatePolicy: &RollingUpdatePolicyProperty{
//   			MaximumBatchSize: &CapacitySizeConfigProperty{
//   				Type: jsii.String("type"),
//   				Value: jsii.Number(123),
//   			},
//
//   			// the properties below are optional
//   			RollbackMaximumBatchSize: &CapacitySizeConfigProperty{
//   				Type: jsii.String("type"),
//   				Value: jsii.Number(123),
//   			},
//   		},
//   		WaitIntervalInSeconds: jsii.Number(123),
//   	},
//   	ImageId: jsii.String("imageId"),
//   	ImageReleaseVersion: jsii.String("imageReleaseVersion"),
//   	InstanceRequirements: &InstanceRequirementsProperty{
//   		InstanceTypes: &[]*string{
//   			jsii.String("instanceTypes"),
//   		},
//   	},
//   	InstanceStorageConfigs: &[]interface{}{
//   		&ClusterInstanceStorageConfigProperty{
//   			EbsVolumeConfig: &ClusterEbsVolumeConfigProperty{
//   				RootVolume: jsii.Boolean(false),
//   				VolumeKmsKeyId: jsii.String("volumeKmsKeyId"),
//   				VolumeSizeInGb: jsii.Number(123),
//   			},
//   			FsxLustreConfig: &ClusterFsxLustreConfigProperty{
//   				DnsName: jsii.String("dnsName"),
//   				MountName: jsii.String("mountName"),
//
//   				// the properties below are optional
//   				MountPath: jsii.String("mountPath"),
//   			},
//   			FsxOpenZfsConfig: &ClusterFsxOpenZfsConfigProperty{
//   				DnsName: jsii.String("dnsName"),
//
//   				// the properties below are optional
//   				MountPath: jsii.String("mountPath"),
//   			},
//   		},
//   	},
//   	InstanceType: jsii.String("instanceType"),
//   	KubernetesConfig: &ClusterKubernetesConfigProperty{
//   		Labels: map[string]*string{
//   			"labelsKey": jsii.String("labels"),
//   		},
//   		Taints: &[]interface{}{
//   			&ClusterKubernetesTaintProperty{
//   				Effect: jsii.String("effect"),
//   				Key: jsii.String("key"),
//
//   				// the properties below are optional
//   				Value: jsii.String("value"),
//   			},
//   		},
//   	},
//   	LifeCycleConfig: &ClusterLifeCycleConfigProperty{
//   		OnCreate: jsii.String("onCreate"),
//   		OnInitComplete: jsii.String("onInitComplete"),
//   		SourceS3Uri: jsii.String("sourceS3Uri"),
//   	},
//   	MinInstanceCount: jsii.Number(123),
//   	NetworkInterface: &ClusterNetworkInterfaceProperty{
//   		InterfaceType: jsii.String("interfaceType"),
//   	},
//   	OnStartDeepHealthChecks: &[]*string{
//   		jsii.String("onStartDeepHealthChecks"),
//   	},
//   	OverrideVpcConfig: &VpcConfigProperty{
//   		SecurityGroupIds: &[]*string{
//   			jsii.String("securityGroupIds"),
//   		},
//   		Subnets: &[]*string{
//   			jsii.String("subnets"),
//   		},
//   	},
//   	ScheduledUpdateConfig: &ScheduledUpdateConfigProperty{
//   		ScheduleExpression: jsii.String("scheduleExpression"),
//
//   		// the properties below are optional
//   		DeploymentConfig: &DeploymentConfigProperty{
//   			AutoRollbackConfiguration: &[]interface{}{
//   				&AlarmDetailsProperty{
//   					AlarmName: jsii.String("alarmName"),
//   				},
//   			},
//   			RollingUpdatePolicy: &RollingUpdatePolicyProperty{
//   				MaximumBatchSize: &CapacitySizeConfigProperty{
//   					Type: jsii.String("type"),
//   					Value: jsii.Number(123),
//   				},
//
//   				// the properties below are optional
//   				RollbackMaximumBatchSize: &CapacitySizeConfigProperty{
//   					Type: jsii.String("type"),
//   					Value: jsii.Number(123),
//   				},
//   			},
//   			WaitIntervalInSeconds: jsii.Number(123),
//   		},
//   	},
//   	SlurmConfig: &ClusterSlurmConfigProperty{
//   		NodeType: jsii.String("nodeType"),
//
//   		// the properties below are optional
//   		PartitionNames: &[]*string{
//   			jsii.String("partitionNames"),
//   		},
//   	},
//   	ThreadsPerCore: jsii.Number(123),
//   	TrainingPlanArn: jsii.String("trainingPlanArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html
//
type CfnCluster_ClusterInstanceGroupProperty struct {
	// The execution role for the instance group to assume.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-executionrole
	//
	ExecutionRole *string `field:"required" json:"executionRole" yaml:"executionRole"`
	// The number of instances in an instance group of the SageMaker HyperPod cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-instancecount
	//
	InstanceCount *float64 `field:"required" json:"instanceCount" yaml:"instanceCount"`
	// The name of the instance group of a SageMaker HyperPod cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-instancegroupname
	//
	InstanceGroupName *string `field:"required" json:"instanceGroupName" yaml:"instanceGroupName"`
	// The configuration for automatic patching of the instance group.
	//
	// Enables workload-aware, patch-level AMI updates.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-autopatchconfig
	//
	AutoPatchConfig interface{} `field:"optional" json:"autoPatchConfig" yaml:"autoPatchConfig"`
	// Specifies the capacity requirements configuration for an instance group.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-capacityrequirements
	//
	CapacityRequirements interface{} `field:"optional" json:"capacityRequirements" yaml:"capacityRequirements"`
	// The number of instances that are currently in the instance group of a SageMaker HyperPod cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-currentcount
	//
	CurrentCount *float64 `field:"optional" json:"currentCount" yaml:"currentCount"`
	// The configuration to use when updating the AMI versions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-deploymentconfig
	//
	DeploymentConfig interface{} `field:"optional" json:"deploymentConfig" yaml:"deploymentConfig"`
	// AMI Id to be used for launching EC2 instances - HyperPodPublicAmiId or CustomAmiId.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-imageid
	//
	ImageId *string `field:"optional" json:"imageId" yaml:"imageId"`
	// The version of the HyperPod-managed AMI for the instance group, in semantic version format MAJOR.MINOR.PATCH (for example, 1.2.3). Supported only for EKS-orchestrated clusters. If omitted at creation, the latest available version is used (or the version of an existing same-architecture instance group when adding a group). Changing this value on an existing instance group triggers a software update via UpdateClusterSoftware. Automatic patching (AutoPatchConfig) and out-of-band software updates can advance the running version past this value; CloudFormation does not revert such changes and may report the property as drifted. Only an explicit change to this value in the template triggers an update.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-imagereleaseversion
	//
	ImageReleaseVersion *string `field:"optional" json:"imageReleaseVersion" yaml:"imageReleaseVersion"`
	// The instance requirements for the instance group.
	//
	// Specifies a list of instance types that can be used.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-instancerequirements
	//
	InstanceRequirements interface{} `field:"optional" json:"instanceRequirements" yaml:"instanceRequirements"`
	// The configurations of additional storage specified to the instance group where the instance (node) is launched.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-instancestorageconfigs
	//
	InstanceStorageConfigs interface{} `field:"optional" json:"instanceStorageConfigs" yaml:"instanceStorageConfigs"`
	// The instance type of the instance group of a SageMaker HyperPod cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-instancetype
	//
	InstanceType *string `field:"optional" json:"instanceType" yaml:"instanceType"`
	// Kubernetes configuration for cluster nodes including labels and taints.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-kubernetesconfig
	//
	KubernetesConfig interface{} `field:"optional" json:"kubernetesConfig" yaml:"kubernetesConfig"`
	// The lifecycle configuration for a SageMaker HyperPod cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-lifecycleconfig
	//
	LifeCycleConfig interface{} `field:"optional" json:"lifeCycleConfig" yaml:"lifeCycleConfig"`
	// The minimum number of instances required for the instance group to be InService.
	//
	// MinInstanceCount must be less than or equal to InstanceCount.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-mininstancecount
	//
	MinInstanceCount *float64 `field:"optional" json:"minInstanceCount" yaml:"minInstanceCount"`
	// Specifies the network interface configuration for the instance group.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-networkinterface
	//
	NetworkInterface interface{} `field:"optional" json:"networkInterface" yaml:"networkInterface"`
	// A flag indicating whether deep health checks should be performed when the HyperPod cluster instance group is created or updated.
	//
	// Deep health checks are comprehensive, invasive tests that validate the health of the underlying hardware and infrastructure components.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-onstartdeephealthchecks
	//
	OnStartDeepHealthChecks *[]*string `field:"optional" json:"onStartDeepHealthChecks" yaml:"onStartDeepHealthChecks"`
	// The customized Amazon VPC configuration at the instance group level that overrides the default Amazon VPC configuration of the SageMaker HyperPod cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-overridevpcconfig
	//
	OverrideVpcConfig interface{} `field:"optional" json:"overrideVpcConfig" yaml:"overrideVpcConfig"`
	// The configuration object of the schedule that SageMaker follows when updating the AMI.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-scheduledupdateconfig
	//
	ScheduledUpdateConfig interface{} `field:"optional" json:"scheduledUpdateConfig" yaml:"scheduledUpdateConfig"`
	// Slurm configuration for the instance group.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-slurmconfig
	//
	SlurmConfig interface{} `field:"optional" json:"slurmConfig" yaml:"slurmConfig"`
	// The number of threads per CPU core you specified under `CreateCluster` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-threadspercore
	//
	ThreadsPerCore *float64 `field:"optional" json:"threadsPerCore" yaml:"threadsPerCore"`
	// The Amazon Resource Name (ARN) of the training plan to use for this cluster instance group.
	//
	// For more information about how to reserve GPU capacity for your SageMaker HyperPod clusters using Amazon SageMaker Training Plan, see CreateTrainingPlan.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-cluster-clusterinstancegroup.html#cfn-sagemaker-cluster-clusterinstancegroup-trainingplanarn
	//
	TrainingPlanArn *string `field:"optional" json:"trainingPlanArn" yaml:"trainingPlanArn"`
}

