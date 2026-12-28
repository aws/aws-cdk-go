package awsses


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const replyEngineProperty: ses.CfnMailManagerRuleSetPropsMixin.ReplyEngineProperty = {
//     agentCoreHarness: {
//       agentHarnessArn: 'agentHarnessArn',
//       harnessQualifier: 'harnessQualifier',
//     },
//     agentCoreRuntime: {
//       agentRuntimeArn: 'agentRuntimeArn',
//       runtimeQualifier: 'runtimeQualifier',
//     },
//     lambda: {
//       functionArn: 'functionArn',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-replyengine.html
//
type CfnMailManagerRuleSetPropsMixin_ReplyEngineProperty struct {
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

