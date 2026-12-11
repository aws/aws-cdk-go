package awsnetworkmanager

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnSseConnectPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnSseConnectMixinProps := &CfnSseConnectMixinProps{
//   	Description: jsii.String("description"),
//   	SseLicenseModel: jsii.String("sseLicenseModel"),
//   	SseRegions: &[]interface{}{
//   		&SseRegionProperty{
//   			RegionName: jsii.String("regionName"),
//   		},
//   	},
//   	SseVendor: jsii.String("sseVendor"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkmanager-sseconnect.html
//
type CfnSseConnectMixinProps struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkmanager-sseconnect.html#cfn-networkmanager-sseconnect-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkmanager-sseconnect.html#cfn-networkmanager-sseconnect-sselicensemodel
	//
	SseLicenseModel *string `field:"optional" json:"sseLicenseModel" yaml:"sseLicenseModel"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkmanager-sseconnect.html#cfn-networkmanager-sseconnect-sseregions
	//
	SseRegions interface{} `field:"optional" json:"sseRegions" yaml:"sseRegions"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkmanager-sseconnect.html#cfn-networkmanager-sseconnect-ssevendor
	//
	SseVendor *string `field:"optional" json:"sseVendor" yaml:"sseVendor"`
	// An array of key-value pairs to apply to this resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkmanager-sseconnect.html#cfn-networkmanager-sseconnect-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

