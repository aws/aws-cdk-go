package awsamplifygen3


// The Git repository the app builds from.
//
// Specify exactly one source.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   appSourceConfigProperty := &AppSourceConfigProperty{
//   	GitHubSource: &GitHubSourceProperty{
//   		ProductionBranch: jsii.String("productionBranch"),
//   		RepositoryUrl: jsii.String("repositoryUrl"),
//   	},
//   	GitLabSource: &GitLabSourceProperty{
//   		Owner: jsii.String("owner"),
//   		ProductionBranch: jsii.String("productionBranch"),
//   		RepositoryUrl: jsii.String("repositoryUrl"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-appsourceconfig.html
//
type CfnAppPropsMixin_AppSourceConfigProperty struct {
	// A GitHub repository source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-appsourceconfig.html#cfn-amplifygen3-app-appsourceconfig-githubsource
	//
	GitHubSource interface{} `field:"optional" json:"gitHubSource" yaml:"gitHubSource"`
	// A GitLab repository source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-appsourceconfig.html#cfn-amplifygen3-app-appsourceconfig-gitlabsource
	//
	GitLabSource interface{} `field:"optional" json:"gitLabSource" yaml:"gitLabSource"`
}

