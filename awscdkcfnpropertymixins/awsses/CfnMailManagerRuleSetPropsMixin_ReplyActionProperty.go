package awsses


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   replyActionProperty := &ReplyActionProperty{
//   	ActionFailurePolicy: jsii.String("actionFailurePolicy"),
//   	ConfigurationSetName: jsii.String("configurationSetName"),
//   	Engine: &ReplyEngineProperty{
//   		AgentCoreHarness: &AgentCoreHarnessReplyEngineProperty{
//   			AgentHarnessArn: jsii.String("agentHarnessArn"),
//   			HarnessQualifier: jsii.String("harnessQualifier"),
//   		},
//   		AgentCoreRuntime: &AgentCoreRuntimeReplyEngineProperty{
//   			AgentRuntimeArn: jsii.String("agentRuntimeArn"),
//   			RuntimeQualifier: jsii.String("runtimeQualifier"),
//   		},
//   		Lambda: &LambdaReplyEngineProperty{
//   			FunctionArn: jsii.String("functionArn"),
//   		},
//   	},
//   	FromEmailAddress: jsii.String("fromEmailAddress"),
//   	RetryTimeMinutes: jsii.Number(123),
//   	RoleArn: jsii.String("roleArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-replyaction.html
//
type CfnMailManagerRuleSetPropsMixin_ReplyActionProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-replyaction.html#cfn-ses-mailmanagerruleset-replyaction-actionfailurepolicy
	//
	ActionFailurePolicy *string `field:"optional" json:"actionFailurePolicy" yaml:"actionFailurePolicy"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-replyaction.html#cfn-ses-mailmanagerruleset-replyaction-configurationsetname
	//
	ConfigurationSetName *string `field:"optional" json:"configurationSetName" yaml:"configurationSetName"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-replyaction.html#cfn-ses-mailmanagerruleset-replyaction-engine
	//
	Engine interface{} `field:"optional" json:"engine" yaml:"engine"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-replyaction.html#cfn-ses-mailmanagerruleset-replyaction-fromemailaddress
	//
	FromEmailAddress *string `field:"optional" json:"fromEmailAddress" yaml:"fromEmailAddress"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-replyaction.html#cfn-ses-mailmanagerruleset-replyaction-retrytimeminutes
	//
	RetryTimeMinutes *float64 `field:"optional" json:"retryTimeMinutes" yaml:"retryTimeMinutes"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-replyaction.html#cfn-ses-mailmanagerruleset-replyaction-rolearn
	//
	RoleArn *string `field:"optional" json:"roleArn" yaml:"roleArn"`
}

