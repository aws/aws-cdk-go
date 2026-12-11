package awsecs

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Complete base service properties that are required to be supplied by the implementation of the BaseService class.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//   import "github.com/aws/aws-cdk-go/awscdk"
//   import "github.com/aws/aws-cdk-go/awscdk"
//   import "github.com/aws/aws-cdk-go/awscdk"
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var cluster Cluster
//   var containerDefinition ContainerDefinition
//   var deploymentLifecycleHookTarget IDeploymentLifecycleHookTarget
//   var keyRef IKeyRef
//   var logDriver LogDriver
//   var namespace INamespace
//   var role Role
//   var serviceManagedVolume ServiceManagedVolume
//   var taskDefinitionRevision TaskDefinitionRevision
//
//   baseServiceProps := &BaseServiceProps{
//   	Cluster: cluster,
//   	LaunchType: awscdk.Aws_ecs.LaunchType_EC2,
//
//   	// the properties below are optional
//   	BakeTime: cdk.Duration_Minutes(jsii.Number(30)),
//   	CanaryConfiguration: &TrafficShiftConfig{
//   		StepBakeTime: cdk.Duration_*Minutes(jsii.Number(30)),
//   		StepPercent: jsii.Number(123),
//   	},
//   	CapacityProviderStrategies: &[]CapacityProviderStrategy{
//   		&CapacityProviderStrategy{
//   			CapacityProvider: jsii.String("capacityProvider"),
//
//   			// the properties below are optional
//   			Base: jsii.Number(123),
//   			Weight: jsii.Number(123),
//   		},
//   	},
//   	CircuitBreaker: &DeploymentCircuitBreaker{
//   		Enable: jsii.Boolean(false),
//   		Rollback: jsii.Boolean(false),
//   	},
//   	CloudMapOptions: &CloudMapOptions{
//   		CloudMapNamespace: namespace,
//   		Container: containerDefinition,
//   		ContainerPort: jsii.Number(123),
//   		DnsRecordType: awscdk.Aws_servicediscovery.DnsRecordType_A,
//   		DnsTtl: cdk.Duration_*Minutes(jsii.Number(30)),
//   		FailureThreshold: jsii.Number(123),
//   		Name: jsii.String("name"),
//   	},
//   	DeploymentAlarms: &DeploymentAlarmConfig{
//   		AlarmNames: &[]*string{
//   			jsii.String("alarmNames"),
//   		},
//
//   		// the properties below are optional
//   		Behavior: awscdk.*Aws_ecs.AlarmBehavior_ROLLBACK_ON_ALARM,
//   	},
//   	DeploymentController: &DeploymentController{
//   		Type: awscdk.*Aws_ecs.DeploymentControllerType_ECS,
//   	},
//   	DeploymentStrategy: awscdk.*Aws_ecs.DeploymentStrategy_ROLLING,
//   	DesiredCount: jsii.Number(123),
//   	EnableECSManagedTags: jsii.Boolean(false),
//   	EnableExecuteCommand: jsii.Boolean(false),
//   	ForceNewDeployment: &ForceNewDeployment{
//   		Enabled: jsii.Boolean(false),
//
//   		// the properties below are optional
//   		Nonce: jsii.String("nonce"),
//   	},
//   	HealthCheckGracePeriod: cdk.Duration_*Minutes(jsii.Number(30)),
//   	LifecycleHooks: &[]IDeploymentLifecycleHookTarget{
//   		deploymentLifecycleHookTarget,
//   	},
//   	LinearConfiguration: &TrafficShiftConfig{
//   		StepBakeTime: cdk.Duration_*Minutes(jsii.Number(30)),
//   		StepPercent: jsii.Number(123),
//   	},
//   	MaxHealthyPercent: jsii.Number(123),
//   	MinHealthyPercent: jsii.Number(123),
//   	PropagateTags: awscdk.*Aws_ecs.PropagatedTagSource_SERVICE,
//   	ServiceConnectConfiguration: &ServiceConnectProps{
//   		AccessLogConfiguration: &ServiceConnectAccessLogConfiguration{
//   			Format: awscdk.*Aws_ecs.ServiceConnectAccessLogFormat_TEXT,
//
//   			// the properties below are optional
//   			IncludeQueryParameters: jsii.Boolean(false),
//   		},
//   		LogDriver: logDriver,
//   		Namespace: jsii.String("namespace"),
//   		Services: &[]ServiceConnectService{
//   			&ServiceConnectService{
//   				PortMappingName: jsii.String("portMappingName"),
//
//   				// the properties below are optional
//   				DiscoveryName: jsii.String("discoveryName"),
//   				DnsName: jsii.String("dnsName"),
//   				IdleTimeout: cdk.Duration_*Minutes(jsii.Number(30)),
//   				IngressPortOverride: jsii.Number(123),
//   				PerRequestTimeout: cdk.Duration_*Minutes(jsii.Number(30)),
//   				Port: jsii.Number(123),
//   				Tls: &ServiceConnectTlsConfiguration{
//   					AwsPcaAuthorityArn: jsii.String("awsPcaAuthorityArn"),
//   					KmsKey: keyRef,
//   					Role: role,
//   				},
//   			},
//   		},
//   	},
//   	ServiceName: jsii.String("serviceName"),
//   	TaskDefinitionRevision: taskDefinitionRevision,
//   	VolumeConfigurations: &[]ServiceManagedVolume{
//   		serviceManagedVolume,
//   	},
//   }
//
type BaseServiceProps struct {
	// The name of the cluster that hosts the service.
	Cluster ICluster `field:"required" json:"cluster" yaml:"cluster"`
	// bake time minutes for service.
	// Default: - none.
	//
	BakeTime awscdk.Duration `field:"optional" json:"bakeTime" yaml:"bakeTime"`
	// Configuration for canary deployment strategy.
	//
	// Only valid when deploymentStrategy is set to CANARY.
	// Default: - no canary configuration.
	//
	CanaryConfiguration *TrafficShiftConfig `field:"optional" json:"canaryConfiguration" yaml:"canaryConfiguration"`
	// A list of Capacity Provider strategies used to place a service.
	// Default: - undefined.
	//
	CapacityProviderStrategies *[]*CapacityProviderStrategy `field:"optional" json:"capacityProviderStrategies" yaml:"capacityProviderStrategies"`
	// Whether to enable the deployment circuit breaker.
	//
	// If this property is defined, circuit breaker will be implicitly
	// enabled.
	// Default: - disabled.
	//
	CircuitBreaker *DeploymentCircuitBreaker `field:"optional" json:"circuitBreaker" yaml:"circuitBreaker"`
	// The options for configuring an Amazon ECS service to use service discovery.
	// Default: - AWS Cloud Map service discovery is not enabled.
	//
	CloudMapOptions *CloudMapOptions `field:"optional" json:"cloudMapOptions" yaml:"cloudMapOptions"`
	// The alarm(s) to monitor during deployment, and behavior to apply if at least one enters a state of alarm during the deployment or bake time.
	// Default: - No alarms will be monitored during deployment.
	//
	DeploymentAlarms *DeploymentAlarmConfig `field:"optional" json:"deploymentAlarms" yaml:"deploymentAlarms"`
	// Specifies which deployment controller to use for the service.
	//
	// For more information, see
	// [Amazon ECS Deployment Types](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/deployment-types.html)
	// Default: - Rolling update (ECS).
	//
	DeploymentController *DeploymentController `field:"optional" json:"deploymentController" yaml:"deploymentController"`
	// The deployment strategy to use for the service.
	// Default: ROLLING.
	//
	DeploymentStrategy DeploymentStrategy `field:"optional" json:"deploymentStrategy" yaml:"deploymentStrategy"`
	// The desired number of instantiations of the task definition to keep running on the service.
	// Default: - When creating the service, default is 1; when updating the service, default uses
	// the current task number.
	//
	DesiredCount *float64 `field:"optional" json:"desiredCount" yaml:"desiredCount"`
	// Specifies whether to enable Amazon ECS managed tags for the tasks within the service.
	//
	// For more information, see
	// [Tagging Your Amazon ECS Resources](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/ecs-using-tags.html)
	// Default: false.
	//
	EnableECSManagedTags *bool `field:"optional" json:"enableECSManagedTags" yaml:"enableECSManagedTags"`
	// Whether to enable the ability to execute into a container.
	// Default: - undefined.
	//
	EnableExecuteCommand *bool `field:"optional" json:"enableExecuteCommand" yaml:"enableExecuteCommand"`
	// Configuration for forcing a new deployment of the service.
	//
	// By default, deployments aren't forced. You can use this option to start
	// a new deployment with no service definition changes. For example, you can
	// update a service's tasks to use a newer Docker image with the same
	// image/tag combination (`my_image:latest`) or to roll Fargate tasks onto
	// a newer platform version.
	//
	// This is equivalent to calling the `forceNewDeployment()` method, but allows
	// you to configure it declaratively at construction time, including the ability
	// to explicitly disable it with `enabled: false`.
	// See: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-service-forcenewdeployment.html
	//
	// Default: - no forced deployment.
	//
	ForceNewDeployment *ForceNewDeployment `field:"optional" json:"forceNewDeployment" yaml:"forceNewDeployment"`
	// The period of time, in seconds, that the Amazon ECS service scheduler ignores unhealthy Elastic Load Balancing target health checks after a task has first started.
	// Default: - defaults to 60 seconds if at least one load balancer is in-use and it is not already set.
	//
	HealthCheckGracePeriod awscdk.Duration `field:"optional" json:"healthCheckGracePeriod" yaml:"healthCheckGracePeriod"`
	// The lifecycle hooks to execute during deployment stages.
	// Default: - none;.
	//
	LifecycleHooks *[]IDeploymentLifecycleHookTarget `field:"optional" json:"lifecycleHooks" yaml:"lifecycleHooks"`
	// Configuration for linear deployment strategy.
	//
	// Only valid when deploymentStrategy is set to LINEAR.
	// Default: - no linear configuration.
	//
	LinearConfiguration *TrafficShiftConfig `field:"optional" json:"linearConfiguration" yaml:"linearConfiguration"`
	// The maximum number of tasks, specified as a percentage of the Amazon ECS service's DesiredCount value, that can run in a service during a deployment.
	// Default: - 100 if daemon, otherwise 200.
	//
	MaxHealthyPercent *float64 `field:"optional" json:"maxHealthyPercent" yaml:"maxHealthyPercent"`
	// The minimum number of tasks, specified as a percentage of the Amazon ECS service's DesiredCount value, that must continue to run and remain healthy during a deployment.
	// Default: - 0 if daemon, otherwise 50.
	//
	MinHealthyPercent *float64 `field:"optional" json:"minHealthyPercent" yaml:"minHealthyPercent"`
	// Specifies whether to propagate the tags from the task definition or the service to the tasks in the service.
	//
	// Valid values are: PropagatedTagSource.SERVICE, PropagatedTagSource.TASK_DEFINITION or PropagatedTagSource.NONE
	// Default: PropagatedTagSource.NONE
	//
	PropagateTags PropagatedTagSource `field:"optional" json:"propagateTags" yaml:"propagateTags"`
	// Configuration for Service Connect.
	// Default: No ports are advertised via Service Connect on this service, and the service
	// cannot make requests to other services via Service Connect.
	//
	ServiceConnectConfiguration *ServiceConnectProps `field:"optional" json:"serviceConnectConfiguration" yaml:"serviceConnectConfiguration"`
	// The name of the service.
	// Default: - CloudFormation-generated name.
	//
	ServiceName *string `field:"optional" json:"serviceName" yaml:"serviceName"`
	// Revision number for the task definition or `latest` to use the latest active task revision.
	// Default: - Uses the revision of the passed task definition deployed by CloudFormation.
	//
	TaskDefinitionRevision TaskDefinitionRevision `field:"optional" json:"taskDefinitionRevision" yaml:"taskDefinitionRevision"`
	// Configuration details for a volume used by the service.
	//
	// This allows you to specify
	// details about the EBS volume that can be attached to ECS tasks.
	// Default: - undefined.
	//
	VolumeConfigurations *[]ServiceManagedVolume `field:"optional" json:"volumeConfigurations" yaml:"volumeConfigurations"`
	// The launch type on which to run your service.
	//
	// LaunchType will be omitted if capacity provider strategies are specified on the service.
	// See: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ecs-service.html#cfn-ecs-service-capacityproviderstrategy
	//
	// Valid values are: LaunchType.ECS or LaunchType.FARGATE or LaunchType.EXTERNAL
	//
	LaunchType LaunchType `field:"required" json:"launchType" yaml:"launchType"`
}

