package awsapiportal

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnOrganizationDiscoveryConfiguration`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnOrganizationDiscoveryConfigurationProps := &CfnOrganizationDiscoveryConfigurationProps{
//   	DiscoverySources: &[]*string{
//   		jsii.String("discoverySources"),
//   	},
//
//   	// the properties below are optional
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
type CfnOrganizationDiscoveryConfigurationProps struct {
	// The AWS services whose resources are scanned to discover APIs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-organizationdiscoveryconfiguration.html#cfn-apiportal-organizationdiscoveryconfiguration-discoverysources
	//
	DiscoverySources *[]*string `field:"required" json:"discoverySources" yaml:"discoverySources"`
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
	// The tags associated with the organization discovery configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-organizationdiscoveryconfiguration.html#cfn-apiportal-organizationdiscoveryconfiguration-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

