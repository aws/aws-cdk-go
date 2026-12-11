package awsnetworkfirewall


// A request for Network Firewall to create a NAT gateway for a proxy-mode firewall, one per Availability Zone the firewall serves.
//
// Network Firewall creates the NAT gateway in the specified subnet and the firewall proxies egress traffic through it. The NAT subnet must be a different subnet than the firewall endpoint subnet in the same Availability Zone.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   natGatewayCreateMappingProperty := &NatGatewayCreateMappingProperty{
//   	AllocationIds: &[]*string{
//   		jsii.String("allocationIds"),
//   	},
//   	SubnetId: jsii.String("subnetId"),
//
//   	// the properties below are optional
//   	PrivateIps: &[]*string{
//   		jsii.String("privateIps"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-networkfirewall-firewall-natgatewaycreatemapping.html
//
type CfnFirewall_NatGatewayCreateMappingProperty struct {
	// The allocation IDs of the Elastic IP addresses to assign to the NAT gateway.
	//
	// At least one is required.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-networkfirewall-firewall-natgatewaycreatemapping.html#cfn-networkfirewall-firewall-natgatewaycreatemapping-allocationids
	//
	AllocationIds *[]*string `field:"required" json:"allocationIds" yaml:"allocationIds"`
	// The unique identifier of the subnet that Network Firewall creates the NAT gateway in.
	//
	// This must be a public subnet with a route to an internet gateway.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-networkfirewall-firewall-natgatewaycreatemapping.html#cfn-networkfirewall-firewall-natgatewaycreatemapping-subnetid
	//
	SubnetId *string `field:"required" json:"subnetId" yaml:"subnetId"`
	// The private IPv4 addresses for the NAT gateway, from the NAT subnet's range.
	//
	// Specify one for each Elastic IP in AllocationIds.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-networkfirewall-firewall-natgatewaycreatemapping.html#cfn-networkfirewall-firewall-natgatewaycreatemapping-privateips
	//
	PrivateIps *[]*string `field:"optional" json:"privateIps" yaml:"privateIps"`
}

