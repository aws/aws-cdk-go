package interfacesawsecr


// A reference to a PublicPremiumRepository resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   publicPremiumRepositoryReference := &PublicPremiumRepositoryReference{
//   	PublicPremiumRepositoryArn: jsii.String("publicPremiumRepositoryArn"),
//   	RepositoryName: jsii.String("repositoryName"),
//   }
//
type PublicPremiumRepositoryReference struct {
	// The ARN of the PublicPremiumRepository resource.
	PublicPremiumRepositoryArn *string `field:"required" json:"publicPremiumRepositoryArn" yaml:"publicPremiumRepositoryArn"`
	// The RepositoryName of the PublicPremiumRepository resource.
	RepositoryName *string `field:"required" json:"repositoryName" yaml:"repositoryName"`
}

