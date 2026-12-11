package awsapiportal


// Scopes organization-wide discovery.
//
// Exactly one of ExclusionFilters or InclusionFilters is set.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   discoveryFiltersProperty := &DiscoveryFiltersProperty{
//   	ExclusionFilters: &ExclusionFiltersProperty{
//   		AccountIds: &[]*string{
//   			jsii.String("accountIds"),
//   		},
//   		OrganizationalUnitIds: &[]*string{
//   			jsii.String("organizationalUnitIds"),
//   		},
//   		ResourceArns: &[]*string{
//   			jsii.String("resourceArns"),
//   		},
//   	},
//   	InclusionFilters: &InclusionFiltersProperty{
//   		AccountIds: &[]*string{
//   			jsii.String("accountIds"),
//   		},
//   		OrganizationalUnitIds: &[]*string{
//   			jsii.String("organizationalUnitIds"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-organizationdiscoveryconfiguration-discoveryfilters.html
//
type CfnOrganizationDiscoveryConfigurationPropsMixin_DiscoveryFiltersProperty struct {
	// Resources matching any of these filters are excluded from discovery.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-organizationdiscoveryconfiguration-discoveryfilters.html#cfn-apiportal-organizationdiscoveryconfiguration-discoveryfilters-exclusionfilters
	//
	ExclusionFilters interface{} `field:"optional" json:"exclusionFilters" yaml:"exclusionFilters"`
	// Only resources matching any of these filters are included in discovery.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-organizationdiscoveryconfiguration-discoveryfilters.html#cfn-apiportal-organizationdiscoveryconfiguration-discoveryfilters-inclusionfilters
	//
	InclusionFilters interface{} `field:"optional" json:"inclusionFilters" yaml:"inclusionFilters"`
}

