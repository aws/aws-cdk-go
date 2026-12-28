package awsses


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const lambdaReplyEngineProperty: ses.CfnMailManagerRuleSetPropsMixin.LambdaReplyEngineProperty = {
//     functionArn: 'functionArn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-lambdareplyengine.html
//
type CfnMailManagerRuleSetPropsMixin_LambdaReplyEngineProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-lambdareplyengine.html#cfn-ses-mailmanagerruleset-lambdareplyengine-functionarn
	//
	FunctionArn *string `field:"optional" json:"functionArn" yaml:"functionArn"`
}

