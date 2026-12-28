package awsses


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const replyActionProperty: ses.CfnMailManagerRuleSetPropsMixin.ReplyActionProperty = {
//     actionFailurePolicy: 'actionFailurePolicy',
//     configurationSetName: 'configurationSetName',
//     engine: {
//       agentCoreHarness: {
//         agentHarnessArn: 'agentHarnessArn',
//         harnessQualifier: 'harnessQualifier',
//       },
//       agentCoreRuntime: {
//         agentRuntimeArn: 'agentRuntimeArn',
//         runtimeQualifier: 'runtimeQualifier',
//       },
//       lambda: {
//         functionArn: 'functionArn',
//       },
//     },
//     fromEmailAddress: 'fromEmailAddress',
//     retryTimeMinutes: 123,
//     roleArn: 'roleArn',
//   };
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

