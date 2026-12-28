package awsbedrockagentcore


// CPU configuration for the agent runtime.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cpuConfigurationProperty := &CpuConfigurationProperty{
//   	Architecture: jsii.String("architecture"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-runtime-cpuconfiguration.html
//
type CfnRuntimePropsMixin_CpuConfigurationProperty struct {
	// CPU architecture for the agent runtime.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-runtime-cpuconfiguration.html#cfn-bedrockagentcore-runtime-cpuconfiguration-architecture
	//
	Architecture *string `field:"optional" json:"architecture" yaml:"architecture"`
}

