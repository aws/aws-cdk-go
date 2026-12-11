package interfacesawsagentregistry


// A reference to a Publisher resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   publisherReference := &PublisherReference{
//   	PublisherArn: jsii.String("publisherArn"),
//   }
//
type PublisherReference struct {
	// The PublisherArn of the Publisher resource.
	PublisherArn *string `field:"required" json:"publisherArn" yaml:"publisherArn"`
}

