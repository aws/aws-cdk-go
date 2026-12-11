package interfacesawssagemaker


// A reference to a InferenceRouter resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   inferenceRouterReference := &InferenceRouterReference{
//   	InferenceRouterArn: jsii.String("inferenceRouterArn"),
//   }
//
type InferenceRouterReference struct {
	// The InferenceRouterArn of the InferenceRouter resource.
	InferenceRouterArn *string `field:"required" json:"inferenceRouterArn" yaml:"inferenceRouterArn"`
}

