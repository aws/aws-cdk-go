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
	// The list of AWS Marketplace product IDs for the premium repository.
	//
	// You can specify from one to five product IDs. Your account must own each product, and each product must have an Amazon ECR Public Premium delivery option. You can't specify the same product ID more than once. You can remove a product only while the repository is in the DRAFT state. After the repository leaves the DRAFT state, you can only add products.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ecr-publicpremiumrepository.html#cfn-ecr-publicpremiumrepository-marketplaceproducts
	//
	MarketplaceProducts *[]*string `field:"required" json:"marketplaceProducts" yaml:"marketplaceProducts"`
	// The name to use for the premium repository.
	//
	// You can specify the name on its own (for example nginx-web-app) or prepend a namespace to group the repository into a category (for example project-a/nginx-web-app). You can give a premium repository the same name as a free repository in the same registry.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ecr-publicpremiumrepository.html#cfn-ecr-publicpremiumrepository-repositoryname
	//
	RepositoryName *string `field:"required" json:"repositoryName" yaml:"repositoryName"`
	// The details about the premium repository that are publicly visible in the Amazon ECR Public Gallery.
	//
	// A premium repository is listed in the Amazon ECR Public Gallery when it's AVAILABLE and at least one of its AWS Marketplace products is public. This resource doesn't manage the repository logo.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ecr-publicpremiumrepository.html#cfn-ecr-publicpremiumrepository-repositorycatalogdata
	//
	RepositoryCatalogData interface{} `field:"optional" json:"repositoryCatalogData" yaml:"repositoryCatalogData"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ecr-publicpremiumrepository.html#cfn-ecr-publicpremiumrepository-repositorypolicytext
	//
	RepositoryPolicyText interface{} `field:"optional" json:"repositoryPolicyText" yaml:"repositoryPolicyText"`
	// The state of the premium repository.
	//
	// A premium repository in the DRAFT state is only accessible to you. In the AVAILABLE state, entitled buyers can pull from the repository, and it's listed in the Amazon ECR Public Gallery when at least one of its AWS Marketplace products is public. In the HIDDEN state, the repository isn't listed in the Amazon ECR Public Gallery, but buyers with an active entitlement can still pull from it. A repository can move from DRAFT to AVAILABLE, and between AVAILABLE and HIDDEN. It can't return to DRAFT. If you don't specify a state, the repository is created in DRAFT. You can't create a repository in the HIDDEN state. If you remove State from your template, the state doesn't change.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ecr-publicpremiumrepository.html#cfn-ecr-publicpremiumrepository-state
	//
	State *string `field:"optional" json:"state" yaml:"state"`
	// The metadata that you apply to the premium repository to help categorize and organize your repositories.
	//
	// Each tag consists of a key and a value. You define both of them.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ecr-publicpremiumrepository.html#cfn-ecr-publicpremiumrepository-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

