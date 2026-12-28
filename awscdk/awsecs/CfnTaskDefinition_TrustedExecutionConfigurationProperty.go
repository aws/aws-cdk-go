package awsecs


// The trusted execution configuration for a task.
//
// This configuration controls the isolation mode and attestation policy. You set this configuration when you register a task definition.
//   Trusted execution is supported only for Amazon ECS Managed Instances.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   trustedExecutionConfigurationProperty := &TrustedExecutionConfigurationProperty{
//   	IsolationMode: jsii.String("isolationMode"),
//
//   	// the properties below are optional
//   	AttestationPolicy: jsii.String("attestationPolicy"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-taskdefinition-trustedexecutionconfiguration.html
//
type CfnTaskDefinition_TrustedExecutionConfigurationProperty struct {
	// The isolation mode for tasks that use this task definition.
	//
	// The isolation mode determines how a task is isolated from other tasks on the same Amazon EC2 instance.
	//   +  ``SHARED``: The task shares the underlying Amazon EC2 instance with other tasks. This is the default isolation mode.
	//   +  ``ISOLATED_SANDBOX``: The task runs in its own [Nitro Sandbox](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/amazon-ec2-nitro-sandboxes.html), which is a lightweight virtual machine that is isolated by the AWS Nitro System. Each task's sandbox is isolated from every other task's sandbox on the same Amazon EC2 instance, so one task can't access another task's memory or storage. For more information, see [Isolated and confidential tasks](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/isolated-confidential-tasks.html) in *Amazon Elastic Container Service Developer Guide*.
	//   +  ``CONFIDENTIAL_SANDBOX``: The task runs in its own [Nitro Sandbox](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/amazon-ec2-nitro-sandboxes.html), which is a lightweight virtual machine that is isolated by the AWS Nitro System, with cryptographic attestation. The host can't access the sandbox's memory or storage, and only the approved workload can decrypt data that you encrypt with your KMSlong key. For more information, see [Isolated and confidential tasks](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/isolated-confidential-tasks.html) in *Amazon Elastic Container Service Developer Guide*.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-taskdefinition-trustedexecutionconfiguration.html#cfn-ecs-taskdefinition-trustedexecutionconfiguration-isolationmode
	//
	IsolationMode *string `field:"required" json:"isolationMode" yaml:"isolationMode"`
	// The base64-encoded attestation policy envelope for the task.
	//
	// The policy specifies which containers are allowed to run and the runtime configuration that is cryptographically attested. This parameter is required when ``isolationMode`` is ``CONFIDENTIAL_SANDBOX``.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-taskdefinition-trustedexecutionconfiguration.html#cfn-ecs-taskdefinition-trustedexecutionconfiguration-attestationpolicy
	//
	AttestationPolicy *string `field:"optional" json:"attestationPolicy" yaml:"attestationPolicy"`
}

