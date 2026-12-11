package awscloudwatch


// An AgentCore Runtime target.
//
// Each run specifies one of its endpoints.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   agentCoreRuntimeDefinitionProperty := &AgentCoreRuntimeDefinitionProperty{
//   	RuntimeArn: jsii.String("runtimeArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-experiment-agentcoreruntimedefinition.html
//
type CfnExperimentPropsMixin_AgentCoreRuntimeDefinitionProperty struct {
	// The ARN of the AgentCore Runtime.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-experiment-agentcoreruntimedefinition.html#cfn-cloudwatch-experiment-agentcoreruntimedefinition-runtimearn
	//
	RuntimeArn *string `field:"optional" json:"runtimeArn" yaml:"runtimeArn"`
}

