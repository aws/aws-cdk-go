package awscloudwatch


// The kind of target, with its identity.
//
// Set exactly one member.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var custom interface{}
//
//   targetDefinitionProperty := &TargetDefinitionProperty{
//   	AgentCoreRuntime: &AgentCoreRuntimeDefinitionProperty{
//   		RuntimeArn: jsii.String("runtimeArn"),
//   	},
//   	Custom: custom,
//   	HttpsEndpoint: &HttpsEndpointDefinitionProperty{
//   		BaseUrl: jsii.String("baseUrl"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-experiment-targetdefinition.html
//
type CfnExperimentPropsMixin_TargetDefinitionProperty struct {
	// An AgentCore Runtime target.
	//
	// Each run specifies one of its endpoints.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-experiment-targetdefinition.html#cfn-cloudwatch-experiment-targetdefinition-agentcoreruntime
	//
	AgentCoreRuntime interface{} `field:"optional" json:"agentCoreRuntime" yaml:"agentCoreRuntime"`
	// Any other target, such as a prompt, a model, or a script.
	//
	// Used by runs reported from your own code.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-experiment-targetdefinition.html#cfn-cloudwatch-experiment-targetdefinition-custom
	//
	Custom interface{} `field:"optional" json:"custom" yaml:"custom"`
	// A service target reached over HTTPS.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-experiment-targetdefinition.html#cfn-cloudwatch-experiment-targetdefinition-httpsendpoint
	//
	HttpsEndpoint interface{} `field:"optional" json:"httpsEndpoint" yaml:"httpsEndpoint"`
}

