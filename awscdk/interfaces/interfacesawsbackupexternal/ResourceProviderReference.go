package interfacesawsbackupexternal


// A reference to a ResourceProvider resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   resourceProviderReference := &ResourceProviderReference{
//   	ResourceProviderArn: jsii.String("resourceProviderArn"),
//   }
//
type ResourceProviderReference struct {
	// The Arn of the ResourceProvider resource.
	ResourceProviderArn *string `field:"required" json:"resourceProviderArn" yaml:"resourceProviderArn"`
}

