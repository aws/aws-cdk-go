package interfacesawslambda


// A reference to a Layer resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   layerReference := &LayerReference{
//   	LayerArn: jsii.String("layerArn"),
//   }
//
type LayerReference struct {
	// The Arn of the Layer resource.
	LayerArn *string `field:"required" json:"layerArn" yaml:"layerArn"`
}

