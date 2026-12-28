package awsecs


// The GPU memory and compute limits for a container that shares a GPU by using NVIDIA Multi-Process Service (MPS).
//
// Amazon ECS assigns the container a single GPU that has enough memory available. Other containers that use MPS can share the same GPU.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   nvidiaMpsAllocationProperty := &NvidiaMpsAllocationProperty{
//   	Memory: jsii.Number(123),
//
//   	// the properties below are optional
//   	MaxComputePercent: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-taskdefinition-nvidiampsallocation.html
//
type CfnTaskDefinition_NvidiaMpsAllocationProperty struct {
	// The amount of GPU memory, in MiB, to allocate to the container.
	//
	// Amazon ECS assigns the container a GPU that has at least the specified amount of memory available, and sets the ``CUDA_MPS_PINNED_DEVICE_MEM_LIMIT`` environment variable in the container to limit its memory to this amount. The memory must be available on a single GPU. If more than one container in a task uses ``nvidiaMps``, Amazon ECS assigns them the same GPU, which must have enough memory available for all of them.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-taskdefinition-nvidiampsallocation.html#cfn-ecs-taskdefinition-nvidiampsallocation-memory
	//
	Memory *float64 `field:"required" json:"memory" yaml:"memory"`
	// The maximum percentage of the GPU's compute capacity that the container can use.
	//
	// Amazon ECS sets the ``CUDA_MPS_ACTIVE_THREAD_PERCENTAGE`` environment variable in the container to this value. This value is a limit, not a reservation.
	//  If you don't specify this parameter, Amazon ECS doesn't set ``CUDA_MPS_ACTIVE_THREAD_PERCENTAGE``, and the active thread percentage of the MPS server on the container instance applies. By default, this is 100 percent.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-taskdefinition-nvidiampsallocation.html#cfn-ecs-taskdefinition-nvidiampsallocation-maxcomputepercent
	//
	MaxComputePercent *float64 `field:"optional" json:"maxComputePercent" yaml:"maxComputePercent"`
}

