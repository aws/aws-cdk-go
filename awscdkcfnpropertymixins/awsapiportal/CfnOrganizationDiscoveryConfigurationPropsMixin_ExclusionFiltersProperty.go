package awsapiportal


// Resources matching any of these filters are excluded from discovery.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   exclusionFiltersProperty := &ExclusionFiltersProperty{
//   	AccountIds: &[]*string{
//   		jsii.String("accountIds"),
//   	},
//   	OrganizationalUnitIds: &[]*string{
//   		jsii.String("organizationalUnitIds"),
//   	},
//   	ResourceArns: &[]*string{
//   		jsii.String("resourceArns"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-organizationdiscoveryconfiguration-exclusionfilters.html
//
type CfnOrganizationDiscoveryConfigurationPropsMixin_ExclusionFiltersProperty struct {
	// AWS account IDs to exclude from discovery.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-organizationdiscoveryconfiguration-exclusionfilters.html#cfn-apiportal-organizationdiscoveryconfiguration-exclusionfilters-accountids
	//
	AccountIds *[]*string `field:"optional" json:"accountIds" yaml:"accountIds"`
	// Organizational unit IDs to exclude from discovery.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-organizationdiscoveryconfiguration-exclusionfilters.html#cfn-apiportal-organizationdiscoveryconfiguration-exclusionfilters-organizationalunitids
	//
	OrganizationalUnitIds *[]*string `field:"optional" json:"organizationalUnitIds" yaml:"organizationalUnitIds"`
	// Resource ARNs to exclude from discovery.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-organizationdiscoveryconfiguration-exclusionfilters.html#cfn-apiportal-organizationdiscoveryconfiguration-exclusionfilters-resourcearns
	//
	ResourceArns *[]*string `field:"optional" json:"resourceArns" yaml:"resourceArns"`
}

