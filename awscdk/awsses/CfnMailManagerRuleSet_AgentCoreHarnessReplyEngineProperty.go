package awsses


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   agentCoreHarnessReplyEngineProperty := &AgentCoreHarnessReplyEngineProperty{
//   	AgentHarnessArn: jsii.String("agentHarnessArn"),
//
//   	// the properties below are optional
//   	HarnessQualifier: jsii.String("harnessQualifier"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-agentcoreharnessreplyengine.html
//
type CfnMailManagerRuleSet_AgentCoreHarnessReplyEngineProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-agentcoreharnessreplyengine.html#cfn-ses-mailmanagerruleset-agentcoreharnessreplyengine-agentharnessarn
	//
	AgentHarnessArn *string `field:"required" json:"agentHarnessArn" yaml:"agentHarnessArn"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-agentcoreharnessreplyengine.html#cfn-ses-mailmanagerruleset-agentcoreharnessreplyengine-harnessqualifier
	//
	HarnessQualifier *string `field:"optional" json:"harnessQualifier" yaml:"harnessQualifier"`
}

