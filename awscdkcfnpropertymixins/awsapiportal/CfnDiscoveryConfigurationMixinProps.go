package awsapiportal

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnDiscoveryConfigurationPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnDiscoveryConfigurationMixinProps := &CfnDiscoveryConfigurationMixinProps{
//   	DiscoveryFeatures: &[]*string{
//   		jsii.String("discoveryFeatures"),
//   	},
//   	DiscoverySources: &[]*string{
//   		jsii.String("discoverySources"),
//   	},
//   	ExcludedResources: &[]*string{
//   		jsii.String("excludedResources"),
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-discoveryconfiguration.html
//
type CfnDiscoveryConfigurationMixinProps struct {
	// Optional discovery capabilities to enable.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-discoveryconfiguration.html#cfn-apiportal-discoveryconfiguration-discoveryfeatures
	//
	DiscoveryFeatures *[]*string `field:"optional" json:"discoveryFeatures" yaml:"discoveryFeatures"`
	// The AWS services whose resources are scanned to discover APIs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-discoveryconfiguration.html#cfn-apiportal-discoveryconfiguration-discoverysources
	//
	DiscoverySources *[]*string `field:"optional" json:"discoverySources" yaml:"discoverySources"`
	// ARNs of resources to exclude from discovery.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-discoveryconfiguration.html#cfn-apiportal-discoveryconfiguration-excludedresources
	//
	ExcludedResources *[]*string `field:"optional" json:"excludedResources" yaml:"excludedResources"`
	// The tags associated with the discovery configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-discoveryconfiguration.html#cfn-apiportal-discoveryconfiguration-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

