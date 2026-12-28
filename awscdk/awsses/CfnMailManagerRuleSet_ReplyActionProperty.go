package awsses


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   replyActionProperty := &ReplyActionProperty{
//   	Engine: &ReplyEngineProperty{
//   		AgentCoreHarness: &AgentCoreHarnessReplyEngineProperty{
//   			AgentHarnessArn: jsii.String("agentHarnessArn"),
//
//   			// the properties below are optional
//   			HarnessQualifier: jsii.String("harnessQualifier"),
//   		},
//   		AgentCoreRuntime: &AgentCoreRuntimeReplyEngineProperty{
//   			AgentRuntimeArn: jsii.String("agentRuntimeArn"),
//
//   			// the properties below are optional
//   			RuntimeQualifier: jsii.String("runtimeQualifier"),
//   		},
//   		Lambda: &LambdaReplyEngineProperty{
//   			FunctionArn: jsii.String("functionArn"),
//   		},
//   	},
//   	FromEmailAddress: jsii.String("fromEmailAddress"),
//   	RoleArn: jsii.String("roleArn"),
//
//   	// the properties below are optional
//   	ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   	ConfigurationSetName: jsii.String("configurationSetName"),
//   	RetryTimeMinutes: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-replyaction.html
//
type CfnMailManagerRuleSet_ReplyActionProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-replyaction.html#cfn-ses-mailmanagerruleset-replyaction-engine
	//
	Engine interface{} `field:"required" json:"engine" yaml:"engine"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-replyaction.html#cfn-ses-mailmanagerruleset-replyaction-fromemailaddress
	//
	FromEmailAddress *string `field:"required" json:"fromEmailAddress" yaml:"fromEmailAddress"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-replyaction.html#cfn-ses-mailmanagerruleset-replyaction-rolearn
	//
	RoleArn *string `field:"required" json:"roleArn" yaml:"roleArn"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-replyaction.html#cfn-ses-mailmanagerruleset-replyaction-actionfailurepolicy
	//
	ActionFailurePolicy *string `field:"optional" json:"actionFailurePolicy" yaml:"actionFailurePolicy"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-replyaction.html#cfn-ses-mailmanagerruleset-replyaction-configurationsetname
	//
	ConfigurationSetName *string `field:"optional" json:"configurationSetName" yaml:"configurationSetName"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-replyaction.html#cfn-ses-mailmanagerruleset-replyaction-retrytimeminutes
	//
	RetryTimeMinutes *float64 `field:"optional" json:"retryTimeMinutes" yaml:"retryTimeMinutes"`
}

