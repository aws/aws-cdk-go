package awslambda


// The accelerator resource settings for a Lambda execution environment, including the amount of accelerator memory to allocate.
//
// To use an accelerator, the function must also have a capacity provider configuration (``CapacityProviderConfig``) for Lambda Managed Instances.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   acceleratorConfigProperty := &AcceleratorConfigProperty{
//   	AcceleratorMemorySize: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-lambda-function-acceleratorconfig.html
//
type CfnFunctionPropsMixin_AcceleratorConfigProperty struct {
	// The minimum amount of memory (in GB) of each accelerator device exposed to the execution environment.
	//
	// Lambda might allocate more, depending on the accelerator instance types available. Valid values: 3, 6, 12, 16, 24, 48.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-lambda-function-acceleratorconfig.html#cfn-lambda-function-acceleratorconfig-acceleratormemorysize
	//
	AcceleratorMemorySize *float64 `field:"optional" json:"acceleratorMemorySize" yaml:"acceleratorMemorySize"`
}

