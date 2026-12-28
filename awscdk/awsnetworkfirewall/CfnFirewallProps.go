package awsnetworkfirewall

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnFirewall`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnFirewallProps := &CfnFirewallProps{
//   	FirewallName: jsii.String("firewallName"),
//   	FirewallPolicyArn: jsii.String("firewallPolicyArn"),
//
//   	// the properties below are optional
//   	AvailabilityZoneChangeProtection: jsii.Boolean(false),
//   	AvailabilityZoneMappings: &[]interface{}{
//   		&AvailabilityZoneMappingProperty{
//   			AvailabilityZone: jsii.String("availabilityZone"),
//   		},
//   	},
//   	DeleteAssociatedNatGateways: jsii.Boolean(false),
//   	DeleteProtection: jsii.Boolean(false),
//   	Description: jsii.String("description"),
//   	EnabledAnalysisTypes: &[]*string{
//   		jsii.String("enabledAnalysisTypes"),
//   	},
//   	FirewallPolicyChangeProtection: jsii.Boolean(false),
//   	NatGatewayCreateMappings: &[]interface{}{
//   		&NatGatewayCreateMappingProperty{
//   			AllocationIds: &[]*string{
//   				jsii.String("allocationIds"),
//   			},
//   			SubnetId: jsii.String("subnetId"),
//
//   			// the properties below are optional
//   			PrivateIps: &[]*string{
//   				jsii.String("privateIps"),
//   			},
//   		},
//   	},
//   	NatGatewayMappings: &[]interface{}{
//   		&NatGatewayMappingProperty{
//   			NatGatewayId: jsii.String("natGatewayId"),
//   		},
//   	},
//   	NoSourcePreservation: jsii.Boolean(false),
//   	ProxySettings: &ProxySettingsProperty{
//   		ListenerProperties: &[]interface{}{
//   			&ListenerPropertyProperty{
//   				Port: jsii.Number(123),
//   				Type: jsii.String("type"),
//   			},
//   		},
//   	},
//   	SubnetChangeProtection: jsii.Boolean(false),
//   	SubnetMappings: &[]interface{}{
//   		&SubnetMappingProperty{
//   			SubnetId: jsii.String("subnetId"),
//
//   			// the properties below are optional
//   			IpAddressType: jsii.String("ipAddressType"),
//   		},
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TransitGatewayId: jsii.String("transitGatewayId"),
//   	TransparentFilteringNatScope: jsii.String("transparentFilteringNatScope"),
//   	VpcEndpoint: &VpcEndpointProperty{
//   		SubnetMappings: &[]interface{}{
//   			&SubnetMappingProperty{
//   				SubnetId: jsii.String("subnetId"),
//
//   				// the properties below are optional
//   				IpAddressType: jsii.String("ipAddressType"),
//   			},
//   		},
//   		VpcId: jsii.String("vpcId"),
//   	},
//   	VpcId: jsii.String("vpcId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html
//
type CfnFirewallProps struct {
	// The descriptive name of the firewall.
	//
	// You can't change the name of a firewall after you create it.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html#cfn-networkfirewall-firewall-firewallname
	//
	FirewallName *string `field:"required" json:"firewallName" yaml:"firewallName"`
	// The Amazon Resource Name (ARN) of the firewall policy.
	//
	// The relationship of firewall to firewall policy is many to one. Each firewall requires one firewall policy association, and you can use the same firewall policy for multiple firewalls.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html#cfn-networkfirewall-firewall-firewallpolicyarn
	//
	FirewallPolicyArn interface{} `field:"required" json:"firewallPolicyArn" yaml:"firewallPolicyArn"`
	// A setting indicating whether the firewall is protected against changes to its Availability Zone configuration.
	//
	// When set to `TRUE` , you must first disable this protection before adding or removing Availability Zones.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html#cfn-networkfirewall-firewall-availabilityzonechangeprotection
	//
	AvailabilityZoneChangeProtection interface{} `field:"optional" json:"availabilityZoneChangeProtection" yaml:"availabilityZoneChangeProtection"`
	// The Availability Zones where the firewall endpoints are created for a transit gateway-attached firewall.
	//
	// Each mapping specifies an Availability Zone where the firewall processes traffic.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html#cfn-networkfirewall-firewall-availabilityzonemappings
	//
	AvailabilityZoneMappings interface{} `field:"optional" json:"availabilityZoneMappings" yaml:"availabilityZoneMappings"`
	// Whether deleting a proxy-mode firewall also deletes the NAT gateways that Network Firewall created for it from NatGatewayCreateMappings.
	//
	// Defaults to true. Set to false to keep the NAT gateways; they are released from the firewall and keep working as regular NAT gateways. Elastic IP addresses are never released. NAT gateways that Network Firewall did not create are never deleted. Ignored for a firewall that preserves source IP addresses. This property is write-only.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html#cfn-networkfirewall-firewall-deleteassociatednatgateways
	//
	// Default: - true.
	//
	DeleteAssociatedNatGateways interface{} `field:"optional" json:"deleteAssociatedNatGateways" yaml:"deleteAssociatedNatGateways"`
	// A flag indicating whether it is possible to delete the firewall.
	//
	// A setting of `TRUE` indicates that the firewall is protected against deletion. Use this setting to protect against accidentally deleting a firewall that is in use. When you create a firewall, the operation initializes this flag to `TRUE` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html#cfn-networkfirewall-firewall-deleteprotection
	//
	DeleteProtection interface{} `field:"optional" json:"deleteProtection" yaml:"deleteProtection"`
	// A description of the firewall.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html#cfn-networkfirewall-firewall-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// An optional setting indicating the specific traffic analysis types to enable on the firewall.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html#cfn-networkfirewall-firewall-enabledanalysistypes
	//
	EnabledAnalysisTypes *[]*string `field:"optional" json:"enabledAnalysisTypes" yaml:"enabledAnalysisTypes"`
	// A setting indicating whether the firewall is protected against a change to the firewall policy association.
	//
	// Use this setting to protect against accidentally modifying the firewall policy for a firewall that is in use. When you create a firewall, the operation initializes this setting to `TRUE` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html#cfn-networkfirewall-firewall-firewallpolicychangeprotection
	//
	FirewallPolicyChangeProtection interface{} `field:"optional" json:"firewallPolicyChangeProtection" yaml:"firewallPolicyChangeProtection"`
	// NAT gateways for Network Firewall to create and manage for a proxy-mode firewall, one per Availability Zone the firewall serves.
	//
	// Network Firewall creates each NAT gateway in the given subnet with the given Elastic IPs. To expand the firewall into a new Availability Zone, add an endpoint subnet in that zone to VpcEndpoint.SubnetMappings and a matching entry here. This property is write-only: Network Firewall does not return it.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html#cfn-networkfirewall-firewall-natgatewaycreatemappings
	//
	NatGatewayCreateMappings interface{} `field:"optional" json:"natGatewayCreateMappings" yaml:"natGatewayCreateMappings"`
	// Deprecated.
	//
	// Attaching an existing NAT gateway to a proxy-mode firewall is no longer supported; use NatGatewayCreateMappings so that Network Firewall creates the NAT gateway. A template that sets this property fails.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html#cfn-networkfirewall-firewall-natgatewaymappings
	//
	// Deprecated: this property has been deprecated.
	NatGatewayMappings interface{} `field:"optional" json:"natGatewayMappings" yaml:"natGatewayMappings"`
	// Deprecated.
	//
	// You don't need to specify this property: a firewall that you create with VpcEndpoint and NatGatewayCreateMappings is a proxy-mode firewall. Network Firewall still accepts true, and returns true for a proxy-mode firewall. You can't change this setting after you create the firewall.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html#cfn-networkfirewall-firewall-nosourcepreservation
	//
	// Deprecated: this property has been deprecated.
	NoSourcePreservation interface{} `field:"optional" json:"noSourcePreservation" yaml:"noSourcePreservation"`
	// The proxy listener configuration for a proxy-mode (no source preservation) firewall.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html#cfn-networkfirewall-firewall-proxysettings
	//
	ProxySettings interface{} `field:"optional" json:"proxySettings" yaml:"proxySettings"`
	// A setting indicating whether the firewall is protected against changes to the subnet associations.
	//
	// Use this setting to protect against accidentally modifying the subnet associations for a firewall that is in use. When you create a firewall, the operation initializes this setting to `TRUE` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html#cfn-networkfirewall-firewall-subnetchangeprotection
	//
	SubnetChangeProtection interface{} `field:"optional" json:"subnetChangeProtection" yaml:"subnetChangeProtection"`
	// The primary public subnets that Network Firewall is using for the firewall.
	//
	// Network Firewall creates a firewall endpoint in each subnet. Create a subnet mapping for each Availability Zone where you want to use the firewall.
	//
	// These subnets are all defined for a single, primary VPC, and each must belong to a different Availability Zone. Each of these subnets establishes the availability of the firewall in its Availability Zone.
	//
	// In addition to these subnets, you can define other endpoints for the firewall in `VpcEndpointAssociation` resources. You can define these additional endpoints for any VPC, and for any of the Availability Zones where the firewall resource already has a subnet mapping. VPC endpoint associations give you the ability to protect multiple VPCs using a single firewall, and to define multiple firewall endpoints for a VPC in a single Availability Zone.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html#cfn-networkfirewall-firewall-subnetmappings
	//
	SubnetMappings interface{} `field:"optional" json:"subnetMappings" yaml:"subnetMappings"`
	// An array of key-value pairs to apply to this resource.
	//
	// For more information, see [Tag](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resource-tags.html) .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html#cfn-networkfirewall-firewall-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The unique identifier of the transit gateway associated with this firewall.
	//
	// This field is only present for transit gateway-attached firewalls.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html#cfn-networkfirewall-firewall-transitgatewayid
	//
	TransitGatewayId *string `field:"optional" json:"transitGatewayId" yaml:"transitGatewayId"`
	// For a proxy-mode firewall, how Network Firewall handles traffic that isn't sent to the proxy (transparent traffic) after inspecting it.
	//
	// NAT_ALL sends it out through the firewall's NAT gateway, translating its source address. NAT_NONE returns it to the network without translation. If you don't specify it for a proxy-mode firewall, Network Firewall uses NAT_ALL. You can't change this setting after you create the firewall.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html#cfn-networkfirewall-firewall-transparentfilteringnatscope
	//
	TransparentFilteringNatScope *string `field:"optional" json:"transparentFilteringNatScope" yaml:"transparentFilteringNatScope"`
	// The VPC and endpoint subnets for a proxy-mode firewall.
	//
	// To create a proxy-mode firewall, provide this and NatGatewayCreateMappings instead of the top-level VpcId and SubnetMappings. VpcId can't be changed after creation. To add an Availability Zone, add an endpoint subnet in that zone here together with a matching NatGatewayCreateMappings entry; to remove an Availability Zone, remove its endpoint subnet.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html#cfn-networkfirewall-firewall-vpcendpoint
	//
	VpcEndpoint interface{} `field:"optional" json:"vpcEndpoint" yaml:"vpcEndpoint"`
	// The unique identifier of the VPC where the firewall is in use.
	//
	// You can't change the VPC of a firewall after you create the firewall.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewall.html#cfn-networkfirewall-firewall-vpcid
	//
	VpcId interface{} `field:"optional" json:"vpcId" yaml:"vpcId"`
}

