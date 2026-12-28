package awsses


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const agentCoreRuntimeReplyEngineProperty: ses.CfnMailManagerRuleSetPropsMixin.AgentCoreRuntimeReplyEngineProperty = {
//     agentRuntimeArn: 'agentRuntimeArn',
//     runtimeQualifier: 'runtimeQualifier',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-agentcoreruntimereplyengine.html
//
type CfnMailManagerRuleSetPropsMixin_AgentCoreRuntimeReplyEngineProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-agentcoreruntimereplyengine.html#cfn-ses-mailmanagerruleset-agentcoreruntimereplyengine-agentruntimearn
	//
	AgentRuntimeArn *string `field:"optional" json:"agentRuntimeArn" yaml:"agentRuntimeArn"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-agentcoreruntimereplyengine.html#cfn-ses-mailmanagerruleset-agentcoreruntimereplyengine-runtimequalifier
	//
	RuntimeQualifier *string `field:"optional" json:"runtimeQualifier" yaml:"runtimeQualifier"`
}

