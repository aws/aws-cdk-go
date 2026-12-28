package awsecs


// The type and amount of a resource to assign to a container.
//
// The supported resource types are GPUs and Elastic Inference accelerators. For more information, see [Working with GPUs on Amazon ECS](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/ecs-gpu.html) or [Working with Amazon Elastic Inference on Amazon ECS](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/ecs-inference.html) in the *Amazon Elastic Container Service Developer Guide*
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   resourceRequirementProperty := &ResourceRequirementProperty{
//   	Type: jsii.String("type"),
//
//   	// the properties below are optional
//   	SharingStrategy: &SharingStrategyProperty{
//   		NvidiaMps: &NvidiaMpsAllocationProperty{
//   			Memory: jsii.Number(123),
//
//   			// the properties below are optional
//   			MaxComputePercent: jsii.Number(123),
//   		},
//   	},
//   	Value: jsii.String("value"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-taskdefinition-resourcerequirement.html
//
type CfnTaskDefinition_ResourceRequirementProperty struct {
	// The type of resource to assign to a container.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-taskdefinition-resourcerequirement.html#cfn-ecs-taskdefinition-resourcerequirement-type
	//
	Type *string `field:"required" json:"type" yaml:"type"`
	// The strategy that a container uses to share a GPU with other containers.
	//
	// Specify exactly one member.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-taskdefinition-resourcerequirement.html#cfn-ecs-taskdefinition-resourcerequirement-sharingstrategy
	//
	SharingStrategy interface{} `field:"optional" json:"sharingStrategy" yaml:"sharingStrategy"`
	// The value for the specified resource type.
	//
	// When the type is `GPU` , the value is the number of physical `GPUs` the Amazon ECS container agent reserves for the container. The number of GPUs that's reserved for all containers in a task can't exceed the number of available GPUs on the container instance that the task is launched on.
	//
	// When the type is `InferenceAccelerator` , the `value` matches the `deviceName` for an [InferenceAccelerator](https://docs.aws.amazon.com/AmazonECS/latest/APIReference/API_InferenceAccelerator.html) specified in a task definition.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-taskdefinition-resourcerequirement.html#cfn-ecs-taskdefinition-resourcerequirement-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

