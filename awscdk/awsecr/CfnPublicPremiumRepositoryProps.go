package awsecr

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnPublicPremiumRepository`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var repositoryPolicyText interface{}
//
//   cfnPublicPremiumRepositoryProps := &CfnPublicPremiumRepositoryProps{
//   	MarketplaceProducts: &[]*string{
//   		jsii.String("marketplaceProducts"),
//   	},
//   	RepositoryName: jsii.String("repositoryName"),
//
//   	// the properties below are optional
//   	RepositoryCatalogData: &RepositoryCatalogDataProperty{
//   		AboutText: jsii.String("aboutText"),
//   		Architectures: &[]*string{
//   			jsii.String("architectures"),
//   		},
//   		Categories: &[]*string{
//   			jsii.String("categories"),
//   		},
//   		OperatingSystems: &[]*string{
//   			jsii.String("operatingSystems"),
//   		},
//   		RepositoryDescription: jsii.String("repositoryDescription"),
//   		UsageText: jsii.String("usageText"),
//   	},
//   	RepositoryPolicyText: repositoryPolicyText,
//   	State: jsii.String("state"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ecr-publicpremiumrepository.html
//
type CfnPublicPremiumRepositoryProps struct {
	// The IDs of the AWS Marketplace products that grant access to the premium repository.
	//
	// Buyers entitled to any of these products can pull from the repository. You must own each product as an AWS Marketplace seller.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ecr-publicpremiumrepository.html#cfn-ecr-publicpremiumrepository-marketplaceproducts
	//
	MarketplaceProducts *[]*string `field:"required" json:"marketplaceProducts" yaml:"marketplaceProducts"`
	// The name to use for the premium repository.
	//
	// The repository name may be specified on its own (such as nginx-web-app) or it can be prepended with a namespace to group the repository into a category (such as project-a/nginx-web-app). You can't change the name after the repository is created.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ecr-publicpremiumrepository.html#cfn-ecr-publicpremiumrepository-repositoryname
	//
	RepositoryName *string `field:"required" json:"repositoryName" yaml:"repositoryName"`
	// The details about the premium repository that are displayed in the Amazon ECR Public Gallery.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ecr-publicpremiumrepository.html#cfn-ecr-publicpremiumrepository-repositorycatalogdata
	//
	RepositoryCatalogData interface{} `field:"optional" json:"repositoryCatalogData" yaml:"repositoryCatalogData"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ecr-publicpremiumrepository.html#cfn-ecr-publicpremiumrepository-repositorypolicytext
	//
	RepositoryPolicyText interface{} `field:"optional" json:"repositoryPolicyText" yaml:"repositoryPolicyText"`
	// The state of the premium repository.
	//
	// In DRAFT, only the publisher can access the repository. In AVAILABLE, entitled buyers can pull from the repository and it can appear in the Amazon ECR Public Gallery. In HIDDEN, entitled buyers can still pull but the repository doesn't appear in the Gallery. You can create a repository in DRAFT or AVAILABLE, but not HIDDEN. If you don't specify a state, the repository is created in DRAFT. You can change DRAFT to AVAILABLE, and AVAILABLE to or from HIDDEN. You can't change the state back to DRAFT.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ecr-publicpremiumrepository.html#cfn-ecr-publicpremiumrepository-state
	//
	State *string `field:"optional" json:"state" yaml:"state"`
	// An array of key-value pairs to apply to this resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ecr-publicpremiumrepository.html#cfn-ecr-publicpremiumrepository-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

