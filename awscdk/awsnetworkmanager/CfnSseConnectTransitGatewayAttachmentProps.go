package awsnetworkmanager

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnSseConnectTransitGatewayAttachment`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnSseConnectTransitGatewayAttachmentProps := &CfnSseConnectTransitGatewayAttachmentProps{
//   	SseConnectId: jsii.String("sseConnectId"),
//   	TransitGatewayArn: jsii.String("transitGatewayArn"),
//
//   	// the properties below are optional
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkmanager-sseconnecttransitgatewayattachment.html
//
type CfnSseConnectTransitGatewayAttachmentProps struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkmanager-sseconnecttransitgatewayattachment.html#cfn-networkmanager-sseconnecttransitgatewayattachment-sseconnectid
	//
	SseConnectId *string `field:"required" json:"sseConnectId" yaml:"sseConnectId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkmanager-sseconnecttransitgatewayattachment.html#cfn-networkmanager-sseconnecttransitgatewayattachment-transitgatewayarn
	//
	TransitGatewayArn *string `field:"required" json:"transitGatewayArn" yaml:"transitGatewayArn"`
	// An array of key-value pairs to apply to this resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkmanager-sseconnecttransitgatewayattachment.html#cfn-networkmanager-sseconnecttransitgatewayattachment-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

