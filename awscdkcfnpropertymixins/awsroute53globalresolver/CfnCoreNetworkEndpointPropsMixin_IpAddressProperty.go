package awsroute53globalresolver


// A private DNS IP address of the core network endpoint.
//
// Specify exactly one of Ipv4Address or Ipv6Address. The IP address is the key of the entry: changing it adds the new address and then removes the old one.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_route53globalresolver as route53globalresolver } from '@aws-cdk/cfn-property-mixins';
//   const ipAddressProperty: route53globalresolver.CfnCoreNetworkEndpointPropsMixin.IpAddressProperty = {
//     dnsLabel: 'dnsLabel',
//     ipv4Address: 'ipv4Address',
//     ipv6Address: 'ipv6Address',
//     regions: ['regions'],
//     regionScope: 'regionScope',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53globalresolver-corenetworkendpoint-ipaddress.html
//
type CfnCoreNetworkEndpointPropsMixin_IpAddressProperty struct {
	// Lowercase DNS label for the IP address.
	//
	// The service appends the endpoint ID to build the DNS name. The label of an existing IP address cannot be changed; to use a new label, change the IP address too.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53globalresolver-corenetworkendpoint-ipaddress.html#cfn-route53globalresolver-corenetworkendpoint-ipaddress-dnslabel
	//
	DnsLabel *string `field:"optional" json:"dnsLabel" yaml:"dnsLabel"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53globalresolver-corenetworkendpoint-ipaddress.html#cfn-route53globalresolver-corenetworkendpoint-ipaddress-ipv4address
	//
	Ipv4Address *string `field:"optional" json:"ipv4Address" yaml:"ipv4Address"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53globalresolver-corenetworkendpoint-ipaddress.html#cfn-route53globalresolver-corenetworkendpoint-ipaddress-ipv6address
	//
	Ipv6Address *string `field:"optional" json:"ipv6Address" yaml:"ipv6Address"`
	// Regions that serve the IP address.
	//
	// Required when RegionScope is REGIONAL and not allowed when it is ALL. Must be a subset of AvailableRegions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53globalresolver-corenetworkendpoint-ipaddress.html#cfn-route53globalresolver-corenetworkendpoint-ipaddress-regions
	//
	Regions *[]*string `field:"optional" json:"regions" yaml:"regions"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53globalresolver-corenetworkendpoint-ipaddress.html#cfn-route53globalresolver-corenetworkendpoint-ipaddress-regionscope
	//
	RegionScope *string `field:"optional" json:"regionScope" yaml:"regionScope"`
}

