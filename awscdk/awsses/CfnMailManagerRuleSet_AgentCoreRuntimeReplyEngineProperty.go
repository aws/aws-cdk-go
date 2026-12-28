package awsses


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   agentCoreRuntimeReplyEngineProperty := &AgentCoreRuntimeReplyEngineProperty{
//   	AgentRuntimeArn: jsii.String("agentRuntimeArn"),
//
//   	// the properties below are optional
//   	RuntimeQualifier: jsii.String("runtimeQualifier"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-agentcoreruntimereplyengine.html
//
type CfnMailManagerRuleSet_AgentCoreRuntimeReplyEngineProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-agentcoreruntimereplyengine.html#cfn-ses-mailmanagerruleset-agentcoreruntimereplyengine-agentruntimearn
	//
	AgentRuntimeArn *string `field:"required" json:"agentRuntimeArn" yaml:"agentRuntimeArn"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-agentcoreruntimereplyengine.html#cfn-ses-mailmanagerruleset-agentcoreruntimereplyengine-runtimequalifier
	//
	RuntimeQualifier *string `field:"optional" json:"runtimeQualifier" yaml:"runtimeQualifier"`
}

