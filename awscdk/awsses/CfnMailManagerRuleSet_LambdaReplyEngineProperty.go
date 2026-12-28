package awsses


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   lambdaReplyEngineProperty := &LambdaReplyEngineProperty{
//   	FunctionArn: jsii.String("functionArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-lambdareplyengine.html
//
type CfnMailManagerRuleSet_LambdaReplyEngineProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-mailmanagerruleset-lambdareplyengine.html#cfn-ses-mailmanagerruleset-lambdareplyengine-functionarn
	//
	FunctionArn *string `field:"required" json:"functionArn" yaml:"functionArn"`
}

