package awscodedeploy


// The configuration for automatically rolling back deployments in a given Deployment Group.
//
// Example:
//   import autoscaling "github.com/aws/aws-cdk-go/awscdk"
//   import cloudwatch "github.com/aws/aws-cdk-go/awscdk"
//
//   var application ServerApplication
//   var asg AutoScalingGroup
//   var alarm Alarm
//
//   deploymentGroup := codedeploy.NewServerDeploymentGroup(this, jsii.String("CodeDeployDeploymentGroup"), &ServerDeploymentGroupProps{
//   	Application: Application,
//   	DeploymentGroupName: jsii.String("MyDeploymentGroup"),
//   	AutoScalingGroups: &[]IAutoScalingGroup{
//   		asg,
//   	},
//   	// adds User Data that installs the CodeDeploy agent on your auto-scaling groups hosts
//   	// default: true
//   	InstallAgent: jsii.Boolean(true),
//   	// adds EC2 instances matching tags
//   	Ec2InstanceTags: codedeploy.NewInstanceTagSet(map[string][]*string{
//   		// any instance with tags satisfying
//   		// key1=v1 or key1=v2 or key2 (any value) or value v3 (any key)
//   		// will match this group
//   		"key1": []*string{
//   			jsii.String("v1"),
//   			jsii.String("v2"),
//   		},
//   		"key2": []*string{
//   		},
//   		"": []*string{
//   			jsii.String("v3"),
//   		},
//   	}),
//   	// adds on-premise instances matching tags
//   	OnPremiseInstanceTags: codedeploy.NewInstanceTagSet(map[string][]*string{
//   		"key1": []*string{
//   			jsii.String("v1"),
//   			jsii.String("v2"),
//   		},
//   	}, map[string][]*string{
//   		"key2": []*string{
//   			jsii.String("v3"),
//   		},
//   	}),
//   	// CloudWatch alarms
//   	Alarms: &[]IAlarmRef{
//   		alarm,
//   	},
//   	// whether to ignore failure to fetch the status of alarms from CloudWatch
//   	// default: false
//   	IgnorePollAlarmsFailure: jsii.Boolean(false),
//   	// whether to skip the step of checking CloudWatch alarms during the deployment process
//   	// default: false
//   	IgnoreAlarmConfiguration: jsii.Boolean(false),
//   	// auto-rollback configuration
//   	AutoRollback: &AutoRollbackConfig{
//   		FailedDeployment: jsii.Boolean(true),
//   		 // default: true
//   		StoppedDeployment: jsii.Boolean(true),
//   		 // default: false
//   		DeploymentInAlarm: jsii.Boolean(true),
//   	},
//   	// whether the deployment group was configured to have CodeDeploy install a termination hook into an Auto Scaling group
//   	// default: false
//   	TerminationHook: jsii.Boolean(true),
//   })
//
type AutoRollbackConfig struct {
	// Whether to automatically roll back a deployment during which one of the configured CloudWatch alarms for this Deployment Group went off.
	// Default: true if you've provided any Alarms with the `alarms` property, false otherwise.
	//
	DeploymentInAlarm *bool `field:"optional" json:"deploymentInAlarm" yaml:"deploymentInAlarm"`
	// Whether to automatically roll back a deployment that fails.
	// Default: true.
	//
	FailedDeployment *bool `field:"optional" json:"failedDeployment" yaml:"failedDeployment"`
	// Whether to automatically roll back a deployment that was manually stopped.
	// Default: false.
	//
	StoppedDeployment *bool `field:"optional" json:"stoppedDeployment" yaml:"stoppedDeployment"`
}

