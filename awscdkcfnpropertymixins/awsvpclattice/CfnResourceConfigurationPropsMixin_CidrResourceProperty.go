package awsvpclattice


// The CIDR ranges that make up a CIDR resource configuration.
//
// Only valid when ResourceConfigurationType is CIDR, and the resource gateway must have ResourceConfigDnsResolution set to IN_VPC.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_vpclattice as vpclattice } from '@aws-cdk/cfn-property-mixins';
//   const cidrResourceProperty: vpclattice.CfnResourceConfigurationPropsMixin.CidrResourceProperty = {
//     cidrRanges: ['cidrRanges'],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-vpclattice-resourceconfiguration-cidrresource.html
//
type CfnResourceConfigurationPropsMixin_CidrResourceProperty struct {
	// The IPv4 CIDR ranges reachable through this resource configuration, in CIDR notation (for example, 10.0.0.0/24).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-vpclattice-resourceconfiguration-cidrresource.html#cfn-vpclattice-resourceconfiguration-cidrresource-cidrranges
	//
	CidrRanges *[]*string `field:"optional" json:"cidrRanges" yaml:"cidrRanges"`
}

