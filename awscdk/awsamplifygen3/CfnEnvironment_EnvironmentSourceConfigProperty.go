package awsamplifygen3


// The source configuration of the environment.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   environmentSourceConfigProperty := &EnvironmentSourceConfigProperty{
//   	GitSource: &GitSourceProperty{
//   		BranchMatchPatterns: &[]*string{
//   			jsii.String("branchMatchPatterns"),
//   		},
//
//   		// the properties below are optional
//   		DeploymentTriggerEvents: &[]*string{
//   			jsii.String("deploymentTriggerEvents"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-environmentsourceconfig.html
//
type CfnEnvironment_EnvironmentSourceConfigProperty struct {
	// The Git branches the environment deploys from.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-environmentsourceconfig.html#cfn-amplifygen3-environment-environmentsourceconfig-gitsource
	//
	GitSource interface{} `field:"required" json:"gitSource" yaml:"gitSource"`
}

