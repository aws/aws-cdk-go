package interfacesawsnetworkmanager


// A reference to a SseConnectTransitGatewayAttachment resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   sseConnectTransitGatewayAttachmentReference := &SseConnectTransitGatewayAttachmentReference{
//   	SseConnectTransitGatewayAttachmentArn: jsii.String("sseConnectTransitGatewayAttachmentArn"),
//   }
//
type SseConnectTransitGatewayAttachmentReference struct {
	// The Arn of the SseConnectTransitGatewayAttachment resource.
	SseConnectTransitGatewayAttachmentArn *string `field:"required" json:"sseConnectTransitGatewayAttachmentArn" yaml:"sseConnectTransitGatewayAttachmentArn"`
}

