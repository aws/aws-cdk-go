package awsecr


// The details about the premium repository that are publicly visible in the Amazon ECR Public Gallery.
//
// A premium repository is listed in the Amazon ECR Public Gallery when it's AVAILABLE and at least one of its AWS Marketplace products is public. This resource doesn't manage the repository logo.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   repositoryCatalogDataProperty := &RepositoryCatalogDataProperty{
//   	AboutText: jsii.String("aboutText"),
//   	Architectures: &[]*string{
//   		jsii.String("architectures"),
//   	},
//   	Categories: &[]*string{
//   		jsii.String("categories"),
//   	},
//   	OperatingSystems: &[]*string{
//   		jsii.String("operatingSystems"),
//   	},
//   	RepositoryDescription: jsii.String("repositoryDescription"),
//   	UsageText: jsii.String("usageText"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecr-publicpremiumrepository-repositorycatalogdata.html
//
type CfnPublicPremiumRepositoryPropsMixin_RepositoryCatalogDataProperty struct {
	// A detailed description of the contents of the repository.
	//
	// It's publicly visible in the Amazon ECR Public Gallery. The text must be in markdown format.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecr-publicpremiumrepository-repositorycatalogdata.html#cfn-ecr-publicpremiumrepository-repositorycatalogdata-abouttext
	//
	AboutText *string `field:"optional" json:"aboutText" yaml:"aboutText"`
	// The system architectures that the images in the repository are compatible with.
	//
	// On the Amazon ECR Public Gallery, the following supported architectures appear as badges on the repository and are used as search filters: ARM, ARM 64, x86, and x86-64. If you add an unsupported architecture, it's associated with the repository and can be retrieved using the API but isn't discoverable in the Amazon ECR Public Gallery.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecr-publicpremiumrepository-repositorycatalogdata.html#cfn-ecr-publicpremiumrepository-repositorycatalogdata-architectures
	//
	Architectures *[]*string `field:"optional" json:"architectures" yaml:"architectures"`
	// The categories that the repository belongs to in the Amazon ECR Public Gallery.
	//
	// You can specify up to three categories, and each category can only be specified once.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecr-publicpremiumrepository-repositorycatalogdata.html#cfn-ecr-publicpremiumrepository-repositorycatalogdata-categories
	//
	Categories *[]*string `field:"optional" json:"categories" yaml:"categories"`
	// The operating systems that the images in the repository are compatible with.
	//
	// On the Amazon ECR Public Gallery, the following supported operating systems appear as badges on the repository and are used as search filters: Linux and Windows. If you add an unsupported operating system, it's associated with the repository and can be retrieved using the API but isn't discoverable in the Amazon ECR Public Gallery.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecr-publicpremiumrepository-repositorycatalogdata.html#cfn-ecr-publicpremiumrepository-repositorycatalogdata-operatingsystems
	//
	OperatingSystems *[]*string `field:"optional" json:"operatingSystems" yaml:"operatingSystems"`
	// A short description of the contents of the repository.
	//
	// This text appears in both the image details and also when searching for repositories on the Amazon ECR Public Gallery.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecr-publicpremiumrepository-repositorycatalogdata.html#cfn-ecr-publicpremiumrepository-repositorycatalogdata-repositorydescription
	//
	RepositoryDescription *string `field:"optional" json:"repositoryDescription" yaml:"repositoryDescription"`
	// Detailed information about how to use the contents of the repository.
	//
	// It's publicly visible in the Amazon ECR Public Gallery. The usage text provides context, support information, and additional usage details for users of the repository. The text must be in markdown format.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecr-publicpremiumrepository-repositorycatalogdata.html#cfn-ecr-publicpremiumrepository-repositorycatalogdata-usagetext
	//
	UsageText *string `field:"optional" json:"usageText" yaml:"usageText"`
}

