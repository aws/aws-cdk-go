package awsamplifygen3


// The Git branches the environment deploys from.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   gitSourceProperty := &GitSourceProperty{
//   	BranchMatchPatterns: &[]*string{
//   		jsii.String("branchMatchPatterns"),
//   	},
//
//   	// the properties below are optional
//   	DeploymentTriggerEvents: &[]*string{
//   		jsii.String("deploymentTriggerEvents"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-gitsource.html
//
type CfnEnvironment_GitSourceProperty struct {
	// Patterns of the branches that the environment deploys.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-gitsource.html#cfn-amplifygen3-environment-gitsource-branchmatchpatterns
	//
	BranchMatchPatterns *[]*string `field:"required" json:"branchMatchPatterns" yaml:"branchMatchPatterns"`
	// The Git events that start a deployment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-gitsource.html#cfn-amplifygen3-environment-gitsource-deploymenttriggerevents
	//
	DeploymentTriggerEvents *[]*string `field:"optional" json:"deploymentTriggerEvents" yaml:"deploymentTriggerEvents"`
}

