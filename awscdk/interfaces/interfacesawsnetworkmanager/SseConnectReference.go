package interfacesawsnetworkmanager


// A reference to a SseConnect resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   sseConnectReference := &SseConnectReference{
//   	SseConnectArn: jsii.String("sseConnectArn"),
//   }
//
type SseConnectReference struct {
	// The Arn of the SseConnect resource.
	SseConnectArn *string `field:"required" json:"sseConnectArn" yaml:"sseConnectArn"`
}

