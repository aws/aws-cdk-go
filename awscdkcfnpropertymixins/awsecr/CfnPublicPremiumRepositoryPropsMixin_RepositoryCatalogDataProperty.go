package awsecr


// The details about the premium repository that are displayed in the Amazon ECR Public Gallery.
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
	// Provide a detailed description of the repository.
	//
	// Identify what is included in the repository, any licensing details, or other relevant information.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecr-publicpremiumrepository-repositorycatalogdata.html#cfn-ecr-publicpremiumrepository-repositorycatalogdata-abouttext
	//
	AboutText *string `field:"optional" json:"aboutText" yaml:"aboutText"`
	// Select the system architectures that the images in your repository are compatible with.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecr-publicpremiumrepository-repositorycatalogdata.html#cfn-ecr-publicpremiumrepository-repositorycatalogdata-architectures
	//
	Architectures *[]*string `field:"optional" json:"architectures" yaml:"architectures"`
	// Select up to three categories that describe the images in your repository.
	//
	// Categories help buyers find the repository in the Amazon ECR Public Gallery.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecr-publicpremiumrepository-repositorycatalogdata.html#cfn-ecr-publicpremiumrepository-repositorycatalogdata-categories
	//
	Categories *[]*string `field:"optional" json:"categories" yaml:"categories"`
	// Select the operating systems that the images in your repository are compatible with.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecr-publicpremiumrepository-repositorycatalogdata.html#cfn-ecr-publicpremiumrepository-repositorycatalogdata-operatingsystems
	//
	OperatingSystems *[]*string `field:"optional" json:"operatingSystems" yaml:"operatingSystems"`
	// The description of the premium repository.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecr-publicpremiumrepository-repositorycatalogdata.html#cfn-ecr-publicpremiumrepository-repositorycatalogdata-repositorydescription
	//
	RepositoryDescription *string `field:"optional" json:"repositoryDescription" yaml:"repositoryDescription"`
	// Provide detailed information about how to use the images in the repository.
	//
	// This provides context, support information, and additional usage details for users of the repository.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecr-publicpremiumrepository-repositorycatalogdata.html#cfn-ecr-publicpremiumrepository-repositorycatalogdata-usagetext
	//
	UsageText *string `field:"optional" json:"usageText" yaml:"usageText"`
}

