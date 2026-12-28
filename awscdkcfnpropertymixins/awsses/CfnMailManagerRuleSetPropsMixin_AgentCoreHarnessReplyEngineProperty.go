package awsses


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const agentCoreHarnessReplyEngineProperty: ses.CfnMailManagerRuleSetPropsMixin.AgentCoreHarnessReplyEngineProperty = {
//     agentHarnessArn: 'agentHarnessArn',
//     harnessQualifier: 'harnessQualifier',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-agentcoreharnessreplyengine.html
//
type CfnMailManagerRuleSetPropsMixin_AgentCoreHarnessReplyEngineProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-agentcoreharnessreplyengine.html#cfn-ses-mailmanagerruleset-agentcoreharnessreplyengine-agentharnessarn
	//
	AgentHarnessArn *string `field:"optional" json:"agentHarnessArn" yaml:"agentHarnessArn"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-agentcoreharnessreplyengine.html#cfn-ses-mailmanagerruleset-agentcoreharnessreplyengine-harnessqualifier
	//
	HarnessQualifier *string `field:"optional" json:"harnessQualifier" yaml:"harnessQualifier"`
}

