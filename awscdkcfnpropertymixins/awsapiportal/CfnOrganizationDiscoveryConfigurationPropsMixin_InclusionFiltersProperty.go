package awsapiportal


// Only resources matching any of these filters are included in discovery.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   inclusionFiltersProperty := &InclusionFiltersProperty{
//   	AccountIds: &[]*string{
//   		jsii.String("accountIds"),
//   	},
//   	OrganizationalUnitIds: &[]*string{
//   		jsii.String("organizationalUnitIds"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-organizationdiscoveryconfiguration-inclusionfilters.html
//
type CfnOrganizationDiscoveryConfigurationPropsMixin_InclusionFiltersProperty struct {
	// AWS account IDs to include in discovery.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-organizationdiscoveryconfiguration-inclusionfilters.html#cfn-apiportal-organizationdiscoveryconfiguration-inclusionfilters-accountids
	//
	AccountIds *[]*string `field:"optional" json:"accountIds" yaml:"accountIds"`
	// Organizational unit IDs to include in discovery.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-organizationdiscoveryconfiguration-inclusionfilters.html#cfn-apiportal-organizationdiscoveryconfiguration-inclusionfilters-organizationalunitids
	//
	OrganizationalUnitIds *[]*string `field:"optional" json:"organizationalUnitIds" yaml:"organizationalUnitIds"`
}

