package awsbedrockagentcore


// The CPU options for the instances.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cpuOptionsProperty := &CpuOptionsProperty{
//   	NestedVirtualization: jsii.String("nestedVirtualization"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-capacityprovider-cpuoptions.html
//
type CfnCapacityProviderPropsMixin_CpuOptionsProperty struct {
	// Indicates whether nested virtualization is enabled on the instances, which exposes hardware virtualization (KVM) to agents.
	//
	// Default: DISABLED.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-capacityprovider-cpuoptions.html#cfn-bedrockagentcore-capacityprovider-cpuoptions-nestedvirtualization
	//
	NestedVirtualization *string `field:"optional" json:"nestedVirtualization" yaml:"nestedVirtualization"`
}

