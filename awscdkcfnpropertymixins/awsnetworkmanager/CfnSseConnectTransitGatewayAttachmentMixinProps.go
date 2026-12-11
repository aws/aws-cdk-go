package awsnetworkmanager

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnSseConnectTransitGatewayAttachmentPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnSseConnectTransitGatewayAttachmentMixinProps := &CfnSseConnectTransitGatewayAttachmentMixinProps{
//   	SseConnectId: jsii.String("sseConnectId"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TransitGatewayArn: jsii.String("transitGatewayArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkmanager-sseconnecttransitgatewayattachment.html
//
type CfnSseConnectTransitGatewayAttachmentMixinProps struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkmanager-sseconnecttransitgatewayattachment.html#cfn-networkmanager-sseconnecttransitgatewayattachment-sseconnectid
	//
	SseConnectId *string `field:"optional" json:"sseConnectId" yaml:"sseConnectId"`
	// An array of key-value pairs to apply to this resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkmanager-sseconnecttransitgatewayattachment.html#cfn-networkmanager-sseconnecttransitgatewayattachment-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkmanager-sseconnecttransitgatewayattachment.html#cfn-networkmanager-sseconnecttransitgatewayattachment-transitgatewayarn
	//
	TransitGatewayArn *string `field:"optional" json:"transitGatewayArn" yaml:"transitGatewayArn"`
}

