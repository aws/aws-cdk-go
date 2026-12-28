package awsses


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   replyEngineProperty := &ReplyEngineProperty{
//   	AgentCoreHarness: &AgentCoreHarnessReplyEngineProperty{
//   		AgentHarnessArn: jsii.String("agentHarnessArn"),
//
//   		// the properties below are optional
//   		HarnessQualifier: jsii.String("harnessQualifier"),
//   	},
//   	AgentCoreRuntime: &AgentCoreRuntimeReplyEngineProperty{
//   		AgentRuntimeArn: jsii.String("agentRuntimeArn"),
//
//   		// the properties below are optional
//   		RuntimeQualifier: jsii.String("runtimeQualifier"),
//   	},
//   	Lambda: &LambdaReplyEngineProperty{
//   		FunctionArn: jsii.String("functionArn"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-replyengine.html
//
type CfnMailManagerRuleSet_ReplyEngineProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-replyengine.html#cfn-ses-mailmanagerruleset-replyengine-agentcoreharness
	//
	AgentCoreHarness interface{} `field:"optional" json:"agentCoreHarness" yaml:"agentCoreHarness"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-replyengine.html#cfn-ses-mailmanagerruleset-replyengine-agentcoreruntime
	//
	AgentCoreRuntime interface{} `field:"optional" json:"agentCoreRuntime" yaml:"agentCoreRuntime"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-replyengine.html#cfn-ses-mailmanagerruleset-replyengine-lambda
	//
	Lambda interface{} `field:"optional" json:"lambda" yaml:"lambda"`
}

