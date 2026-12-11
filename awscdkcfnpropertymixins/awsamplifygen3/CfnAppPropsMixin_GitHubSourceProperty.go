package awsamplifygen3


// A GitHub repository source.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   gitHubSourceProperty := &GitHubSourceProperty{
//   	ProductionBranch: jsii.String("productionBranch"),
//   	RepositoryUrl: jsii.String("repositoryUrl"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-githubsource.html
//
type CfnAppPropsMixin_GitHubSourceProperty struct {
	// The branch that the production environment deploys.
	//
	// CreateApp uses it only to set the branch patterns of the production and preview environments; the app does not keep it.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-githubsource.html#cfn-amplifygen3-app-githubsource-productionbranch
	//
	ProductionBranch *string `field:"optional" json:"productionBranch" yaml:"productionBranch"`
	// The URL of the repository.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-githubsource.html#cfn-amplifygen3-app-githubsource-repositoryurl
	//
	RepositoryUrl *string `field:"optional" json:"repositoryUrl" yaml:"repositoryUrl"`
}

