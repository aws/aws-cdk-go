package awsvpclattice


// The domain name of the resource configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_vpclattice as vpclattice } from '@aws-cdk/cfn-property-mixins';
//   const dnsResourceProperty: vpclattice.CfnResourceConfigurationPropsMixin.DnsResourceProperty = {
//     domainName: 'domainName',
//     ipAddressType: 'ipAddressType',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-vpclattice-resourceconfiguration-dnsresource.html
//
type CfnResourceConfigurationPropsMixin_DnsResourceProperty struct {
	// The domain name of the resource configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-vpclattice-resourceconfiguration-dnsresource.html#cfn-vpclattice-resourceconfiguration-dnsresource-domainname
	//
	DomainName *string `field:"optional" json:"domainName" yaml:"domainName"`
	// The IP address type for the resource configuration.
	//
	// Dualstack is not currently supported.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-vpclattice-resourceconfiguration-dnsresource.html#cfn-vpclattice-resourceconfiguration-dnsresource-ipaddresstype
	//
	IpAddressType *string `field:"optional" json:"ipAddressType" yaml:"ipAddressType"`
}

