package awsapiportal

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnOrganizationDiscoveryConfigurationPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnOrganizationDiscoveryConfigurationMixinProps := &CfnOrganizationDiscoveryConfigurationMixinProps{
//   	DiscoveryFeatures: &[]*string{
//   		jsii.String("discoveryFeatures"),
//   	},
//   	DiscoveryFilters: &DiscoveryFiltersProperty{
//   		ExclusionFilters: &ExclusionFiltersProperty{
//   			AccountIds: &[]*string{
//   				jsii.String("accountIds"),
//   			},
//   			OrganizationalUnitIds: &[]*string{
//   				jsii.String("organizationalUnitIds"),
//   			},
//   			ResourceArns: &[]*string{
//   				jsii.String("resourceArns"),
//   			},
//   		},
//   		InclusionFilters: &InclusionFiltersProperty{
//   			AccountIds: &[]*string{
//   				jsii.String("accountIds"),
//   			},
//   			OrganizationalUnitIds: &[]*string{
//   				jsii.String("organizationalUnitIds"),
//   			},
//   		},
//   	},
//   	DiscoverySources: &[]*string{
//   		jsii.String("discoverySources"),
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-organizationdiscoveryconfiguration.html
//
type CfnOrganizationDiscoveryConfigurationMixinProps struct {
	// Optional discovery capabilities to enable.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-organizationdiscoveryconfiguration.html#cfn-apiportal-organizationdiscoveryconfiguration-discoveryfeatures
	//
	DiscoveryFeatures *[]*string `field:"optional" json:"discoveryFeatures" yaml:"discoveryFeatures"`
	// Scopes organization-wide discovery.
	//
	// Exactly one of ExclusionFilters or InclusionFilters is set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-organizationdiscoveryconfiguration.html#cfn-apiportal-organizationdiscoveryconfiguration-discoveryfilters
	//
	DiscoveryFilters interface{} `field:"optional" json:"discoveryFilters" yaml:"discoveryFilters"`
	// The AWS services whose resources are scanned to discover APIs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-organizationdiscoveryconfiguration.html#cfn-apiportal-organizationdiscoveryconfiguration-discoverysources
	//
	DiscoverySources *[]*string `field:"optional" json:"discoverySources" yaml:"discoverySources"`
	// The tags associated with the organization discovery configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-organizationdiscoveryconfiguration.html#cfn-apiportal-organizationdiscoveryconfiguration-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

