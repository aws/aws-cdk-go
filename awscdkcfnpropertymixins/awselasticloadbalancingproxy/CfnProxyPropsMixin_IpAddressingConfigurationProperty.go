package awselasticloadbalancingproxy


// The IP addressing configuration of the proxy.
//
// This configuration cannot be changed after the proxy is created.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   ipAddressingConfigurationProperty := &IpAddressingConfigurationProperty{
//   	Ipv4Addressability: jsii.String("ipv4Addressability"),
//   	Ipv6Addressability: jsii.String("ipv6Addressability"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-elasticloadbalancingproxy-proxy-ipaddressingconfiguration.html
//
type CfnProxyPropsMixin_IpAddressingConfigurationProperty struct {
	// The IPv4 addressability of the proxy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-elasticloadbalancingproxy-proxy-ipaddressingconfiguration.html#cfn-elasticloadbalancingproxy-proxy-ipaddressingconfiguration-ipv4addressability
	//
	Ipv4Addressability *string `field:"optional" json:"ipv4Addressability" yaml:"ipv4Addressability"`
	// The IPv6 addressability of the proxy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-elasticloadbalancingproxy-proxy-ipaddressingconfiguration.html#cfn-elasticloadbalancingproxy-proxy-ipaddressingconfiguration-ipv6addressability
	//
	Ipv6Addressability *string `field:"optional" json:"ipv6Addressability" yaml:"ipv6Addressability"`
}

