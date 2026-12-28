package interfacesawsbackupexternal


// A reference to a ResourceTarget resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   resourceTargetReference := &ResourceTargetReference{
//   	ResourceTargetArn: jsii.String("resourceTargetArn"),
//   }
//
type ResourceTargetReference struct {
	// The Arn of the ResourceTarget resource.
	ResourceTargetArn *string `field:"required" json:"resourceTargetArn" yaml:"resourceTargetArn"`
}

